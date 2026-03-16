package render

import (
	"context"
	"fmt"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"

	"renderer/internal/config"
	"renderer/internal/model"
)

type BrowserManager struct {
	cfg         config.Config
	allocCtx    context.Context
	allocCancel context.CancelFunc
	browserCtx  context.Context
	browserStop context.CancelFunc
	sem         chan struct{}
}

func NewBrowserManager(rootCtx context.Context, cfg config.Config) (*BrowserManager, error) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("no-first-run", true),
		chromedp.Flag("no-default-browser-check", true),
		chromedp.Flag("disable-background-networking", true),
		chromedp.Flag("disable-renderer-backgrounding", true),
	)
	if cfg.ChromeBin != "" {
		opts = append(opts, chromedp.ExecPath(cfg.ChromeBin))
	}

	allocCtx, allocCancel := chromedp.NewExecAllocator(rootCtx, opts...)
	browserCtx, browserStop := chromedp.NewContext(allocCtx)

	if err := chromedp.Run(browserCtx); err != nil {
		allocCancel()
		browserStop()
		return nil, fmt.Errorf("failed to initialize browser: %w", err)
	}

	return &BrowserManager{
		cfg:         cfg,
		allocCtx:    allocCtx,
		allocCancel: allocCancel,
		browserCtx:  browserCtx,
		browserStop: browserStop,
		sem:         make(chan struct{}, cfg.MaxConcurrency),
	}, nil
}

func (m *BrowserManager) Close() {
	m.browserStop()
	m.allocCancel()
}

func (m *BrowserManager) Ready() bool {
	return m.allocCtx != nil && m.browserCtx != nil
}

func (m *BrowserManager) Render(ctx context.Context, req model.RenderRequest) ([]byte, error) {
	select {
	case m.sem <- struct{}{}:
		defer func() { <-m.sem }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, req.Timeout())
	defer cancel()

	tabCtx, tabCancel := chromedp.NewContext(timeoutCtx)
	defer tabCancel()

	var png []byte
	tasks := chromedp.Tasks{
		network.Enable(),
		network.SetBlockedURLS([]string{"*.mp4", "*.webm", "*.mov", "*.avi", "*.woff", "*.woff2", "*doubleclick*", "*googletagmanager*"}),
		chromedp.EmulateViewport(int64(req.Width), int64(req.Height), chromedp.EmulateScale(req.DeviceScaleFactor)),
		chromedp.Navigate(req.URL),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(time.Duration(m.cfg.SettleDelayMS) * time.Millisecond),
	}

	if req.FullPage {
		tasks = append(tasks, chromedp.FullScreenshot(&png, 100))
	} else {
		tasks = append(tasks, chromedp.CaptureScreenshot(&png))
	}

	if err := chromedp.Run(tabCtx, tasks...); err != nil {
		return nil, fmt.Errorf("render failed: %w", err)
	}
	return png, nil
}
