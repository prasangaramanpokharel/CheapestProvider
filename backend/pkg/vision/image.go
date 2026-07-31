package vision

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"math"

	_ "image/gif"
	_ "image/png"

	"golang.org/x/image/draw"
)

const (
	defaultMaxSize   = 1024
	defaultMaxBytes  = 20 << 20
	defaultMaxPixels = 50_000_000
	jpegQuality      = 85
)

func (c *Client) optimizeImage(data []byte) ([]byte, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, fmt.Errorf("invalid image dimensions (%dx%d)", cfg.Width, cfg.Height)
	}
	if cfg.Width > c.maxPixels/cfg.Height {
		return nil, fmt.Errorf("image too large (%dx%d, max %d pixels)", cfg.Width, cfg.Height, c.maxPixels)
	}

	// DecodeConfig consumed the header, so decode from a fresh reader.
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}

	if cfg.Width > c.maxSize || cfg.Height > c.maxSize {
		src = resizeImage(src, c.maxSize)
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, src, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, fmt.Errorf("encode jpeg: %w", err)
	}
	return buf.Bytes(), nil
}

func resizeImage(src image.Image, maxSize int) image.Image {
	b := src.Bounds()
	srcW, srcH := b.Dx(), b.Dy()

	dstW, dstH := maxSize, maxSize
	if srcW >= srcH {
		dstH = int(math.Round(float64(srcH) * float64(maxSize) / float64(srcW)))
	} else {
		dstW = int(math.Round(float64(srcW) * float64(maxSize) / float64(srcH)))
	}
	dstW = max(dstW, 1)
	dstH = max(dstH, 1)

	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	return dst
}
