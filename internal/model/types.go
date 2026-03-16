package model

import (
	"errors"
	"strings"
	"time"
)

type RenderRequest struct {
	URL               string  `json:"url"`
	Width             int     `json:"width"`
	Height            int     `json:"height"`
	FullPage          bool    `json:"fullPage"`
	TimeoutMS         int     `json:"timeoutMs"`
	DeviceScaleFactor float64 `json:"deviceScaleFactor"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func (r *RenderRequest) ApplyDefaults(defaultTimeoutMS int) {
	if r.Width == 0 {
		r.Width = 1280
	}
	if r.Height == 0 {
		r.Height = 720
	}
	if r.TimeoutMS == 0 {
		r.TimeoutMS = defaultTimeoutMS
	}
	if r.DeviceScaleFactor == 0 {
		r.DeviceScaleFactor = 1
	}
}

func (r RenderRequest) Validate(maxWidth, maxHeight int) error {
	if strings.TrimSpace(r.URL) == "" {
		return errors.New("url is required")
	}
	if r.Width < 320 || r.Width > maxWidth {
		return errors.New("width must be between 320 and max width")
	}
	if r.Height < 240 || r.Height > maxHeight {
		return errors.New("height must be between 240 and max height")
	}
	if r.TimeoutMS < 1000 || r.TimeoutMS > 30000 {
		return errors.New("timeoutMs must be between 1000 and 30000")
	}
	if r.DeviceScaleFactor < 1 || r.DeviceScaleFactor > 2 {
		return errors.New("deviceScaleFactor must be between 1 and 2")
	}
	return nil
}

func (r RenderRequest) Timeout() time.Duration {
	return time.Duration(r.TimeoutMS) * time.Millisecond
}
