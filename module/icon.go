package module

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // register JPEG decoder
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"golang.org/x/image/draw"
	"golang.org/x/image/webp"
)

const (
	MaxIconBytes     = 8 << 20 // 8MB
	IconMaxSize      = 400     // 縮小後の最大辺 (px)
	MaxIconDimension = 12000   // デコードを許可する最大寸法 (px) — ボム対策
)

// iconDir is the absolute directory for icon files.
// Set at startup via SetIconDir so the server works regardless of cwd.
var iconDir = "data/icons"

// SetIconDir sets the absolute icon directory (resolved against the project root).
func SetIconDir(abs string) {
	iconDir = abs
}

var allowedIconTypes = map[string]bool{
	"image/png":  true,
	"image/jpeg": true,
	"image/webp": true,
}

// ProcessIcon reads an uploaded image, validates format/size, resizes it
// to at most IconMaxSize x IconMaxSize (aspect preserved) and returns
// the encoded PNG bytes.
func ProcessIcon(r io.Reader, size int64) ([]byte, error) {
	if size > MaxIconBytes {
		return nil, errors.New("画像は8MB以下で指定してください")
	}
	// 全体をメモリに読み込む (最大8MB)。DecodeConfigとDecodeを別々の
	// 読み込み位置から実行するため、シーク可能なバッファが必要。
	data, err := io.ReadAll(io.LimitReader(r, MaxIconBytes+1))
	if err != nil {
		return nil, errors.New("画像の読み込みに失敗しました")
	}
	if len(data) > MaxIconBytes {
		return nil, errors.New("画像は8MB以下で指定してください")
	}
	headLen := len(data)
	if headLen > 512 {
		headLen = 512
	}
	mime := http.DetectContentType(data[:headLen])
	if !allowedIconTypes[mime] {
		return nil, errors.New("webp / png / jpg の画像を指定してください")
	}

	// デコンプレッションボム対策: フルデコード前にヘッダーだけ読んで寸法を検証する
	var w, h int
	switch mime {
	case "image/webp":
		cfg, err := webp.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return nil, errors.New("画像の読み込みに失敗しました: " + err.Error())
		}
		w, h = cfg.Width, cfg.Height
	default:
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return nil, errors.New("画像の読み込みに失敗しました: " + err.Error())
		}
		w, h = cfg.Width, cfg.Height
	}
	if w <= 0 || h <= 0 || w > MaxIconDimension || h > MaxIconDimension {
		return nil, fmt.Errorf("画像の寸法が不正です (%dx%d)", w, h)
	}

	var img image.Image
	switch mime {
	case "image/webp":
		img, err = webp.Decode(bytes.NewReader(data))
	default:
		img, _, err = image.Decode(bytes.NewReader(data))
	}
	if err != nil {
		return nil, errors.New("画像の読み込みに失敗しました: " + err.Error())
	}

	b := img.Bounds()
	if b.Dx() > IconMaxSize || b.Dy() > IconMaxSize {
		scale := float64(IconMaxSize) / float64(maxInt(b.Dx(), b.Dy()))
		nw := maxInt(1, int(float64(b.Dx())*scale+0.5))
		nh := maxInt(1, int(float64(b.Dy())*scale+0.5))
		dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
		draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Over, nil)
		img = dst
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, errors.New("画像の保存に失敗しました")
	}
	return buf.Bytes(), nil
}

// SaveIcon writes PNG bytes to data/icons/<id>.png and returns the public path.
func SaveIcon(userID uint, data []byte) (string, error) {
	if err := os.MkdirAll(iconDir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(iconDir, fmt.Sprintf("%d.png", userID))
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	return fmt.Sprintf("/api/icon/%d", userID), nil
}

// IconFilePath returns the on-disk path for a user's icon.
func IconFilePath(userID uint) string {
	return filepath.Join(iconDir, fmt.Sprintf("%d.png", userID))
}

// ClearIcon removes the icon file for a user.
func ClearIcon(userID uint) error {
	return os.Remove(IconFilePath(userID))
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
