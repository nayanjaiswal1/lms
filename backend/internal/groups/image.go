package groups

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png" // register PNG decoder
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
)

const (
	maxImageBytes   = 5 << 20 // 5 MB
	imageOutputSize = 512
	imageKeyPrefix  = "group-images"
)

// UploadImage handles POST /api/groups/{groupID}/image — a square-cropped,
// resized cover image replacing the generated initials avatar on the frontend.
func (h *Handler) UploadImage(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	groupID := httputil.URLParam(r, URLParamGroup)

	r.Body = http.MaxBytesReader(w, r.Body, maxImageBytes+1)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Failed to parse multipart form.")
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "image file is required.")
		return
	}
	defer file.Close()

	if header.Size > maxImageBytes {
		httputil.WriteError(w, http.StatusRequestEntityTooLarge, "Image must be under 5 MB.")
		return
	}

	data, err := io.ReadAll(io.LimitReader(file, maxImageBytes+1))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to read image.")
		return
	}
	if int64(len(data)) > maxImageBytes {
		httputil.WriteError(w, http.StatusRequestEntityTooLarge, "Image must be under 5 MB.")
		return
	}

	detected := http.DetectContentType(data[:min(512, len(data))])
	if detected != "image/jpeg" && detected != "image/png" && detected != "image/webp" {
		httputil.WriteError(w, http.StatusUnsupportedMediaType, "Only JPEG, PNG, and WebP images are supported.")
		return
	}

	rndHex, err := randomHex(16)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to process image.")
		return
	}

	var uploadData []byte
	var uploadMime, ext string
	if detected == "image/webp" {
		uploadData, uploadMime, ext = data, "image/webp", ".webp"
	} else {
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			httputil.WriteError(w, http.StatusUnprocessableEntity, "Could not decode image.")
			return
		}
		squared := cropToSquare(img)
		resized := resizeNearest(squared, imageOutputSize, imageOutputSize)
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, resized, &jpeg.Options{Quality: 85}); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to encode image.")
			return
		}
		uploadData, uploadMime, ext = buf.Bytes(), "image/jpeg", ".jpg"
	}

	oldURL, err := h.svc.ImageURL(r.Context(), claims.OrgID, groupID)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	key := fmt.Sprintf("%s/%s/%s%s", imageKeyPrefix, groupID, rndHex, ext)
	publicURL, err := h.store.Upload(r.Context(), key, uploadMime, bytes.NewReader(uploadData), int64(len(uploadData)))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to upload image.")
		return
	}

	if err := h.svc.SetImageURL(r.Context(), claims.OrgID, groupID, &publicURL); err != nil {
		_ = h.store.Delete(r.Context(), key)
		writeDomainError(w, err)
		return
	}

	if oldURL != nil && *oldURL != "" {
		if oldKey := extractMinioKey(*oldURL); oldKey != "" {
			_ = h.store.Delete(r.Context(), oldKey)
		}
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]string{"image_url": publicURL})
}

// DeleteImage handles DELETE /api/groups/{groupID}/image — reverts the
// group to its generated initials avatar.
func (h *Handler) DeleteImage(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	groupID := httputil.URLParam(r, URLParamGroup)

	oldURL, err := h.svc.ImageURL(r.Context(), claims.OrgID, groupID)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	if err := h.svc.SetImageURL(r.Context(), claims.OrgID, groupID, nil); err != nil {
		writeDomainError(w, err)
		return
	}

	if oldURL != nil && *oldURL != "" {
		if oldKey := extractMinioKey(*oldURL); oldKey != "" {
			_ = h.store.Delete(r.Context(), oldKey)
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

// extractMinioKey derives the object key from a public MinIO URL.
func extractMinioKey(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	parts := strings.SplitN(strings.TrimPrefix(u.Path, "/"), "/", 2)
	if len(parts) < 2 {
		return ""
	}
	return parts[1]
}

// cropToSquare returns the largest centered square crop of src.
func cropToSquare(src image.Image) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	side := min(w, h)
	if w == h {
		return src
	}
	offsetX := b.Min.X + (w-side)/2
	offsetY := b.Min.Y + (h-side)/2
	cropRect := image.Rect(offsetX, offsetY, offsetX+side, offsetY+side)

	dst := image.NewRGBA(image.Rect(0, 0, side, side))
	draw.Draw(dst, dst.Bounds(), src, cropRect.Min, draw.Src)
	return dst
}

// resizeNearest scales src to dstW×dstH using nearest-neighbor interpolation.
func resizeNearest(src image.Image, dstW, dstH int) image.Image {
	srcBounds := src.Bounds()
	srcW := srcBounds.Max.X - srcBounds.Min.X
	srcH := srcBounds.Max.Y - srcBounds.Min.Y

	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	if srcW == dstW && srcH == dstH {
		draw.Draw(dst, dst.Bounds(), src, srcBounds.Min, draw.Src)
		return dst
	}

	for y := 0; y < dstH; y++ {
		srcY := srcBounds.Min.Y + (y*srcH)/dstH
		for x := 0; x < dstW; x++ {
			srcX := srcBounds.Min.X + (x*srcW)/dstW
			r, g, b, a := src.At(srcX, srcY).RGBA()
			dst.SetRGBA(x, y, color.RGBA{
				R: uint8(r >> 8),
				G: uint8(g >> 8),
				B: uint8(b >> 8),
				A: uint8(a >> 8),
			})
		}
	}
	return dst
}

func randomHex(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("groups.randomHex: %w", err)
	}
	return hex.EncodeToString(buf), nil
}
