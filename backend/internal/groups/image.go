package groups

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/nayanjaiswal1/kit/authtoken"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/orgstorage"
	"github.com/nayanjaiswal1/kit/httputil"
)

const (
	maxImageBytes   = 5 << 20
	imageOutputSize = 512
	imageKeyPrefix  = "group-images"
)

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

	rndHex := authtoken.RandomHex(16)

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
	if err := h.quota.Reserve(r.Context(), claims.OrgID, key, int64(len(uploadData))); err != nil {
		if !orgstorage.WriteLimitError(w, err) {
			writeDomainError(w, err)
		}
		return
	}
	publicURL, err := h.store.Upload(r.Context(), key, uploadMime, bytes.NewReader(uploadData), int64(len(uploadData)))
	if err != nil {
		h.release(r.Context(), claims.OrgID, key)
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to upload image.")
		return
	}

	if err := h.svc.SetImageURL(r.Context(), claims.OrgID, groupID, &publicURL); err != nil {
		h.deleteImage(r.Context(), claims.OrgID, key)
		writeDomainError(w, err)
		return
	}

	if oldURL != nil && *oldURL != "" {
		if oldKey := extractMinioKey(*oldURL); oldKey != "" {
			h.deleteImage(r.Context(), claims.OrgID, oldKey)
		}
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]string{"image_url": publicURL})
}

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
			h.deleteImage(r.Context(), claims.OrgID, oldKey)
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) deleteImage(ctx context.Context, orgID, key string) {
	if err := h.store.Delete(ctx, key); err != nil {
		slog.ErrorContext(ctx, "groups: delete image", "key", key, "error", err)
		return
	}
	h.release(ctx, orgID, key)
}

func (h *Handler) release(ctx context.Context, orgID, key string) {
	if err := h.quota.Discard(ctx, orgID, key); err != nil {
		slog.ErrorContext(ctx, "groups: release image storage", "key", key, "error", err)
	}
}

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
