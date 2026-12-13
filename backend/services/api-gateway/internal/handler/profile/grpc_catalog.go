package profile

import (
	"context"
	"slices"
	"unicode/utf8"

	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (b grpcProfile) ListCatalog(ctx context.Context, userID string, kind CatalogKind, query CatalogQuery) (CatalogPage, error) {
	ctx, cancel := context.WithTimeout(ctx, profileRPCTimeout)
	defer cancel()
	request := &profilev1.ListCatalogRequest{
		UserId: userID, Kind: toGRPCCatalogKind(kind), Query: query.Query,
		Cursor: query.Cursor, Limit: int32(query.Limit), TagType: query.Type,
	}
	if query.EventID != "" {
		request.EventId = &query.EventID
	}
	response, err := b.client.ListCatalog(ctx, request)
	if err != nil {
		return CatalogPage{}, err
	}
	if response == nil {
		return CatalogPage{}, status.Error(codes.Internal, "Profile returned no catalog page")
	}
	items, err := fromGRPCCatalogTerms(response.GetItems())
	if err != nil {
		return CatalogPage{}, err
	}
	return CatalogPage{Items: items, NextCursor: response.NextCursor}, nil
}

func (b grpcProfile) CreateCatalogTerm(ctx context.Context, userID string, kind CatalogKind, input CatalogTermInput) (CatalogTerm, bool, error) {
	if !slices.Contains(middleware.Roles(ctx), "ADMIN") {
		return CatalogTerm{}, false, status.Error(codes.PermissionDenied, "catalog creation requires admin role")
	}
	ctx, cancel := context.WithTimeout(ctx, profileRPCTimeout)
	defer cancel()
	response, err := b.client.CreateCatalogTerm(ctx, &profilev1.CreateCatalogTermRequest{
		UserId: userID, Kind: toGRPCCatalogKind(kind), Title: input.Title, Scope: input.Scope, EventId: input.EventID,
		Role: "ADMIN", TagType: input.Type,
	})
	if err != nil {
		return CatalogTerm{}, false, err
	}
	term, err := fromGRPCCatalogTerm(response.GetTerm())
	return term, response.GetCreated(), err
}

func toGRPCCatalogKind(kind CatalogKind) profilev1.CatalogKind {
	switch kind {
	case CatalogTags:
		return profilev1.CatalogKind_CATALOG_KIND_TAGS
	case CatalogGoals:
		return profilev1.CatalogKind_CATALOG_KIND_GOALS
	default:
		return profilev1.CatalogKind_CATALOG_KIND_UNSPECIFIED
	}
}

func fromGRPCCatalogTerms(items []*profilev1.CatalogTerm) ([]CatalogTerm, error) {
	terms := make([]CatalogTerm, 0, len(items))
	for _, item := range items {
		term, err := fromGRPCCatalogTerm(item)
		if err != nil {
			return nil, err
		}
		terms = append(terms, term)
	}
	return terms, nil
}

func fromGRPCCatalogTerm(item *profilev1.CatalogTerm) (CatalogTerm, error) {
	if item == nil || !httpinput.IsUUID(item.Id) || item.Title == "" || utf8.RuneCountInString(item.Title) > 80 ||
		(item.Origin != "" && item.Origin != "SYSTEM" && item.Origin != "USER") ||
		(item.TagType != "" && item.TagType != "INTEREST" && item.TagType != "SKILL") {
		return CatalogTerm{}, status.Error(codes.Internal, "Profile returned an invalid catalog term")
	}
	switch item.Scope {
	case "GLOBAL":
		if item.EventId != nil {
			return CatalogTerm{}, status.Error(codes.Internal, "Profile returned an event ID for a global term")
		}
	case "EVENT":
		if !httpinput.IsUUID(item.GetEventId()) {
			return CatalogTerm{}, status.Error(codes.Internal, "Profile returned an invalid catalog event ID")
		}
	default:
		return CatalogTerm{}, status.Error(codes.Internal, "Profile returned an invalid catalog scope")
	}
	return CatalogTerm{ID: item.Id, Title: item.Title, Scope: item.Scope, EventID: item.GetEventId(), Origin: item.Origin, Type: item.TagType}, nil
}
