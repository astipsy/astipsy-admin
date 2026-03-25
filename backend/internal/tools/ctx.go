package tools

import (
	"context"
	"mime/multipart"
)

type tokenCtxKey struct{}
type pathIDCtxKey struct{}
type uploadFileCtxKey struct{}
type clientIPCtxKey struct{}
type userAgentCtxKey struct{}

type userIDCtxKey struct{}

func WithUserID(ctx context.Context, id int32) context.Context {
	return context.WithValue(ctx, userIDCtxKey{}, id)
}

func UserIDFrom(ctx context.Context) int32 {
	v := ctx.Value(userIDCtxKey{})
	return v.(int32)
}

func WithToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, tokenCtxKey{}, token)
}

func TokenFrom(ctx context.Context) string {
	v := ctx.Value(tokenCtxKey{})
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func WithPathID(ctx context.Context, id int) context.Context {
	return context.WithValue(ctx, pathIDCtxKey{}, id)
}

func PathIDFrom(ctx context.Context) (int, bool) {
	v := ctx.Value(pathIDCtxKey{})
	id, ok := v.(int)
	return id, ok
}

func WithUploadFile(ctx context.Context, file *multipart.FileHeader) context.Context {
	return context.WithValue(ctx, uploadFileCtxKey{}, file)
}

func UploadFileFrom(ctx context.Context) *multipart.FileHeader {
	v := ctx.Value(uploadFileCtxKey{})
	if f, ok := v.(*multipart.FileHeader); ok {
		return f
	}
	return nil
}

func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, clientIPCtxKey{}, ip)
}

func ClientIPFrom(ctx context.Context) string {
	v := ctx.Value(clientIPCtxKey{})
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func WithUserAgent(ctx context.Context, ua string) context.Context {
	return context.WithValue(ctx, userAgentCtxKey{}, ua)
}

func UserAgentFrom(ctx context.Context) string {
	v := ctx.Value(userAgentCtxKey{})
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
