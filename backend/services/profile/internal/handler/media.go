package handler

import (
	"context"

	pb "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) GeneratePhotoUploadURL(ctx context.Context, req *pb.GenerateAvatarUploadURLRequest) (*pb.GenerateAvatarUploadURLResponse, error) {
	if req.Position != nil {
		if err := requireCaller(req.GetUserId()); err != nil {
			return nil, err
		}
		key, url, err := h.service.GeneratePhotoUploadURL(ctx, req.GetUserId(), int(req.GetPosition()), req.GetFileSize())
		if err != nil {
			return nil, rpcError(err)
		}
		return &pb.GenerateAvatarUploadURLResponse{ObjectKey: key, UploadUrl: url}, nil
	}
	key, url, err := mediaUploadURL(ctx, req.GetUserId(), req.GetFileSize(), req.GetMaxSize(), h.service.GenerateAvatarUploadURL)
	if err != nil {
		return nil, err
	}
	return &pb.GenerateAvatarUploadURLResponse{ObjectKey: key, UploadUrl: url}, nil
}

func (h *Handler) GenerateAvatarDownloadURL(ctx context.Context, req *pb.GenerateAvatarDownloadURLRequest) (*pb.GenerateAvatarDownloadURLResponse, error) {
	url, err := mediaObjectURL(ctx, req.GetUserId(), req.GetObjectKey(), h.service.GenerateAvatarDownloadURL)
	if err != nil {
		return nil, err
	}
	return &pb.GenerateAvatarDownloadURLResponse{Url: url}, nil
}

func (h *Handler) GenerateAvatarDeleteURL(ctx context.Context, req *pb.GenerateAvatarDeleteURLRequest) (*pb.GenerateAvatarDeleteURLResponse, error) {
	url, err := mediaObjectURL(ctx, req.GetUserId(), req.GetObjectKey(), h.service.GenerateAvatarDeleteURL)
	if err != nil {
		return nil, err
	}
	return &pb.GenerateAvatarDeleteURLResponse{Url: url}, nil
}

func (h *Handler) GenerateResumeUploadURL(ctx context.Context, req *pb.GenerateResumeUploadURLRequest) (*pb.GenerateResumeUploadURLResponse, error) {
	key, url, err := mediaUploadURL(ctx, req.GetUserId(), req.GetFileSize(), req.GetMaxSize(), h.service.GenerateResumeUploadURL)
	if err != nil {
		return nil, err
	}
	return &pb.GenerateResumeUploadURLResponse{ObjectKey: key, UploadUrl: url}, nil
}

func (h *Handler) GenerateResumeDownloadURL(ctx context.Context, req *pb.GenerateResumeDownloadURLRequest) (*pb.GenerateResumeDownloadURLResponse, error) {
	url, err := mediaObjectURL(ctx, req.GetUserId(), req.GetObjectKey(), h.service.GenerateResumeDownloadURL)
	if err != nil {
		return nil, err
	}
	return &pb.GenerateResumeDownloadURLResponse{Url: url}, nil
}

func (h *Handler) GenerateResumeDeleteURL(ctx context.Context, req *pb.GenerateResumeDeleteURLRequest) (*pb.GenerateResumeDeleteURLResponse, error) {
	url, err := mediaObjectURL(ctx, req.GetUserId(), req.GetObjectKey(), h.service.GenerateResumeDeleteURL)
	if err != nil {
		return nil, err
	}
	return &pb.GenerateResumeDeleteURLResponse{Url: url}, nil
}

func mediaUploadURL(ctx context.Context, userID string, fileSize, maxSize int64, generate func(context.Context, string, int64, int64) (string, string, error)) (string, string, error) {
	if err := requireCaller(userID); err != nil {
		return "", "", err
	}
	if fileSize <= 0 || maxSize <= 0 || fileSize > maxSize {
		return "", "", status.Error(codes.InvalidArgument, "file_size must be positive and within max_size")
	}
	key, url, err := generate(ctx, userID, fileSize, maxSize)
	if err != nil {
		return "", "", rpcError(err)
	}
	return key, url, nil
}

func mediaObjectURL(ctx context.Context, userID, key string, generate func(context.Context, string, string) (string, error)) (string, error) {
	if err := requireCaller(userID); err != nil {
		return "", err
	}
	url, err := generate(ctx, userID, key)
	if err != nil {
		return "", rpcError(err)
	}
	return url, nil
}
