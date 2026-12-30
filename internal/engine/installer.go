// Package engine manages downloading, verifying, extracting, tracking, and
// launching portable OpenRCT2 builds across Linux, macOS, and Windows.
package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/lock14/openrct2-cli/internal/catalog"
	"github.com/lock14/openrct2-cli/internal/config"
	"github.com/lock14/openrct2-cli/internal/fsutil"
)

// Installer downloads and deploys portable OpenRCT2 builds from declarative
// channel recipes.
type Installer struct {
	Paths   *config.Paths
	Client  *http.Client
	Out     io.Writer
	APIBase string
	GOOS    string
	GOARCH  string
}

// NewInstaller creates a new OpenRCT2 engine installer targeting paths.
func NewInstaller(paths *config.Paths, out io.Writer) *Installer {
	if out == nil {
		out = io.Discard
	}
	return &Installer{
		Paths:   paths,
		Client:  &http.Client{Timeout: 5 * time.Minute},
		Out:     out,
		APIBase: defaultGitHubAPIBase,
		GOOS:    runtime.GOOS,
		GOARCH:  runtime.GOARCH,
	}
}

func (ins *Installer) goos() string {
	if ins.GOOS != "" {
		return ins.GOOS
	}
	return runtime.GOOS
}

func (ins *Installer) goarch() string {
	if ins.GOARCH != "" {
		return ins.GOARCH
	}
	return runtime.GOARCH
}

// InstallOptions configures an OpenRCT2 engine installation or update check.
type InstallOptions struct {
	Force       bool
	Latest      bool
	CheckUpdate bool
}

// ResolveAsset resolves the pinned SHA-256 release by default, or queries
// GitHub Releases live when useLatest is true. Live upstream assets fail
// closed if a valid 64-character SHA-256 digest is absent.
func (ins *Installer) ResolveAsset(
	ctx context.Context,
	ch catalog.ChannelConfig,
	useLatest bool,
) (string, string, string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	platKey := PlatformKey(ins.goos(), ins.goarch())
	recipe, ok := ch.Platforms[platKey]
	if !ok || recipe.Unsupported {
		return "", "", "", fmt.Errorf("channel %q has no portable build recipe for %s", ch.ID, platKey)
	}

	hasPinned := recipe.Pinned != nil && strings.TrimSpace(recipe.Pinned.URL) != ""
	if !useLatest && hasPinned {
		pinURL := strings.TrimSpace(recipe.Pinned.URL)
		if err := fsutil.ValidateDownloadURL(pinURL); err != nil {
			return "", "", "", fmt.Errorf("invalid pinned release URL for %s: %w", ch.Repo, err)
		}
		pinSum := strings.ToLower(strings.TrimSpace(recipe.Pinned.SHA256))
		if !fsutil.IsValidSHA256(pinSum) {
			return "", "", "", fmt.Errorf(
				"pinned release %s for %s (%s) missing valid 64-character sha256 digest",
				recipe.Pinned.Version, ch.Repo, platKey,
			)
		}
		return recipe.Pinned.Version, pinURL, pinSum, nil
	}

	apiURL, err := buildLatestReleaseAPIURL(ins.APIBase, ch.Repo)
	if err != nil {
		return "", "", "", err
	}
	if apiURL == "" || len(recipe.Assets) == 0 {
		return "", "", "", fmt.Errorf("no matching OpenRCT2 release asset recipe found for %s (%s)", ch.Repo, platKey)
	}

	release, err := fetchLatestRelease(ctx, ins.Client, apiURL)
	if err != nil {
		return "", "", "", fmt.Errorf("resolving %s (%s): %w", ch.Repo, platKey, err)
	}
	dlURL, digest, matched := SelectAsset(recipe, release.Assets)
	if !matched {
		return "", "", "", fmt.Errorf("no asset matched %s patterns in release %s", platKey, release.TagName)
	}
	if err := fsutil.ValidateDownloadURL(dlURL); err != nil {
		return "", "", "", fmt.Errorf("invalid upstream asset URL for %s: %w", release.TagName, err)
	}
	normDigest := strings.ToLower(strings.TrimSpace(digest))
	if !fsutil.IsValidSHA256(normDigest) {
		return "", "", "", fmt.Errorf(
			"upstream release %s asset missing verified sha256 digest; refusing unverified install",
			release.TagName,
		)
	}
	return release.TagName, dlURL, normDigest, nil
}

// Install downloads and installs OpenRCT2 for channel ch. By default it uses
// the curated pinned SHA-256 build without calling the GitHub API. When
// opts.Latest or opts.CheckUpdate is true, upstream release metadata is
// queried and fails closed if a SHA-256 digest is missing.
func (ins *Installer) Install(
	ctx context.Context,
	ch catalog.ChannelConfig,
	opts InstallOptions,
) (*Receipt, error) {
	if ins.Paths == nil {
		return nil, errors.New("nil configuration paths")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	destBin := ins.Paths.ManagedEngineBinaryForOS(ins.goos())
	payloadBin := ins.Paths.EnginePayloadForOS(ins.goos())
	existingReceipt, receiptErr := LoadReceipt(ins.Paths.EngineReceiptFile)
	if receiptErr != nil {
		fmt.Fprintf(ins.Out, "  Warning: ignoring unreadable engine receipt (%v)\n", receiptErr)
	}

	wantLive := opts.Latest || opts.CheckUpdate
	if !opts.Force && !wantLive && IsBinaryReady(destBin) {
		if existingReceipt == nil || strings.EqualFold(existingReceipt.Channel, ch.ID) {
			verLabel := ""
			if existingReceipt != nil && existingReceipt.Tag != "" {
				verLabel = " (" + existingReceipt.Tag + ")"
			}
			fmt.Fprintf(
				ins.Out,
				"✓ %s%s already installed at %s\n",
				ch.EffectiveDisplayName(),
				verLabel,
				destBin,
			)
			return existingReceipt, nil
		}
	}

	tag, dlURL, sha256Hex, err := ins.ResolveAsset(ctx, ch, wantLive)
	if err != nil {
		return nil, err
	}
	if !fsutil.IsValidSHA256(sha256Hex) {
		return nil, fmt.Errorf("refusing unverified engine download for %s (%s)", ch.ID, tag)
	}

	if opts.CheckUpdate && !opts.Force && existingReceipt != nil && IsBinaryReady(destBin) {
		sameChannel := strings.EqualFold(existingReceipt.Channel, ch.ID)
		sameTag := existingReceipt.Tag != "" && existingReceipt.Tag == tag
		sameHash := strings.EqualFold(existingReceipt.SHA256, sha256Hex)
		if sameChannel && sameTag && sameHash {
			fmt.Fprintf(ins.Out, "✓ %s (%s) is already up to date\n", ch.EffectiveDisplayName(), tag)
			return existingReceipt, nil
		}
	}

	fmt.Fprintf(ins.Out, "Installing %s (%s)...\n", ch.EffectiveDisplayName(), tag)
	fmt.Fprintf(ins.Out, "  Downloading %s\n", dlURL)

	tmpDir, err := os.MkdirTemp("", "rct-engine-dl-*")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	tmpPayload := filepath.Join(tmpDir, "payload.bin")
	if _, err := fsutil.DownloadVerifiedContext(ctx, ins.Client, dlURL, tmpPayload, sha256Hex, 0o755); err != nil {
		return nil, fmt.Errorf("downloading engine asset: %w", err)
	}

	if err := ins.deployDownloadedBundle(dlURL, tmpPayload, payloadBin, destBin); err != nil {
		return nil, err
	}

	receipt := Receipt{
		Channel:     ch.ID,
		Tag:         tag,
		SHA256:      sha256Hex,
		BinaryPath:  destBin,
		InstalledAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := SaveReceipt(ins.Paths.EngineReceiptFile, receipt); err != nil {
		return nil, fmt.Errorf("saving engine receipt: %w", err)
	}

	fmt.Fprintf(ins.Out, "✓ Installed %s (%s) to %s\n", ch.EffectiveDisplayName(), tag, destBin)
	return &receipt, nil
}

func (ins *Installer) deployDownloadedBundle(url, tmpPayload, payloadBin, destBin string) error {
	lowerURL := strings.ToLower(url)
	if qIdx := strings.IndexAny(lowerURL, "?#"); qIdx >= 0 {
		lowerURL = lowerURL[:qIdx]
	}

	switch {
	case strings.HasSuffix(lowerURL, ".zip") && ins.goos() == "darwin":
		return ins.installMacAppZip(tmpPayload, destBin)
	case strings.HasSuffix(lowerURL, ".zip") && ins.goos() == "windows":
		return ins.installWindowsPortableZip(tmpPayload, destBin)
	default:
		return ins.installLinuxAppImage(tmpPayload, payloadBin, destBin)
	}
}
