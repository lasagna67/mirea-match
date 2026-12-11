package handler

import (
	"context"

	pb "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) GenerateAvatarUploadURL(ctx context.Context, req *pb.MediaUploadURLRequest) (*pb.MediaUploadURLResponse, error) {
	return mediaUploadURL(ctx, req, h.service.GenerateAvatarUploadURL)
}

func (h *Handler) GenerateAvatarDownloadURL(ctx context.Context, req *pb.MediaObjectURLRequest) (*pb.MediaObjectURLResponse, error) {
	return mediaObjectURL(ctx, req, h.service.GenerateAvatarDownloadURL)
}

func (h *Handler) GenerateAvatarDeleteURL(ctx context.Context, req *pb.MediaObjectURLRequest) (*pb.MediaObjectURLResponse, error) {
	return mediaObjectURL(ctx, req, h.service.GenerateAvatarDeleteURL)
}

func (h *Handler) GenerateResumeUploadURL(ctx context.Context, req *pb.MediaUploadURLRequest) (*pb.MediaUploadURLResponse, error) {
	return mediaUploadURL(ctx, req, h.service.GenerateResumeUploadURL)
}

func (h *Handler) GenerateResumeDownloadURL(ctx context.Context, req *pb.MediaObjectURLRequest) (*pb.MediaObjectURLResponse, error) {
	return mediaObjectURL(ctx, req, h.service.GenerateResumeDownloadURL)
}

func (h *Handler) GenerateResumeDeleteURL(ctx context.Context, req *pb.MediaObjectURLRequest) (*pb.MediaObjectURLResponse, error) {
	return mediaObjectURL(ctx, req, h.service.GenerateResumeDeleteURL)
}

func mediaUploadURL(ctx context.Context, req *pb.MediaUploadURLRequest, generate func(context.Context, string, int64, int64) (string, string, error)) (*pb.MediaUploadURLResponse, error) {
	if err := requireCaller(req.GetUserId()); err != nil {
		return nil, err
	}
	if req.GetFileSize() <= 0 || req.GetMaxSize() <= 0 || req.GetFileSize() > req.GetMaxSize() {
		return nil, status.Error(codes.InvalidArgument, "file_size must be positive and within max_size")
	}
	key, url, err := generate(ctx, req.GetUserId(), req.GetFileSize(), req.GetMaxSize())
	if err != nil {
		return nil, rpcError(err)
	}
	return &pb.MediaUploadURLResponse{ObjectKey: key, UploadUrl: url}, nil
}

func mediaObjectURL(ctx context.Context, req *pb.MediaObjectURLRequest, generate func(context.Context, string, string) (string, error)) (*pb.MediaObjectURLResponse, error) {
	if err := requireCaller(req.GetUserId()); err != nil {
		return nil, err
	}
	url, err := generate(ctx, req.GetUserId(), req.GetObjectKey())
	if err != nil {
		return nil, rpcError(err)
	}
	return &pb.MediaObjectURLResponse{Url: url}, nil
}
