package handler

import (
	"context"

	pb "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) BatchGetPublicProfiles(ctx context.Context, req *pb.BatchGetPublicProfilesRequest) (*pb.BatchGetPublicProfilesResponse, error) {
	if err := requireCaller(req.GetViewerId()); err != nil {
		return nil, err
	}
	userIDs := req.GetUserIds()
	const maxUserIDs = 100
	if len(userIDs) > maxUserIDs {
		return nil, status.Errorf(codes.InvalidArgument, "user_ids can contain at most %d UUIDs", maxUserIDs)
	}
	for _, id := range userIDs {
		if !validUUID(id) {
			return nil, status.Error(codes.InvalidArgument, "user_ids must contain UUIDs")
		}
	}
	profiles, err := h.service.BatchGetPublicProfiles(ctx, req.GetViewerId(), userIDs)
	if err != nil {
		return nil, rpcError(err)
	}
	response := &pb.BatchGetPublicProfilesResponse{Profiles: make([]*pb.BatchPublicProfile, 0, len(profiles))}
	for _, profile := range profiles {
		response.Profiles = append(response.Profiles, &pb.BatchPublicProfile{
			UserId: profile.UserID, DisplayName: profile.DisplayName, AvatarUrl: profile.AvatarURL,
		})
	}
	return response, nil
}
