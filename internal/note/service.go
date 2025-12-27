package note

import (
	"context"

	notev1 "github.com/ahmedadel-1/note-phone/gen/note/v1"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type Service struct {
	notev1.UnimplementedNoteServiceServer
	repo *Repo
}

func NewService(repo *Repo) *Service {
	return &Service{repo: repo}
}

func toPB(n *Note) *notev1.Note {
	return &notev1.Note{
		Id:            n.ID,
		Title:         n.Title,
		Content:       n.Content,
		Phone:         n.Phone,
		CreatedAtUnix: n.CreatedAt.Unix(),
		UpdateAtUnix:  n.UpdatedAt.Unix(),
	}
}

func (s *Service) CreateNote(ctx context.Context, req *notev1.CreateNoteRequest) (*notev1.CreateNoteResponse, error) {
	n := &Note{
		ID:      uuid.NewString(),
		Title:   req.GetTitle(),
		Content: req.GetContent(),
		Phone:   req.GetPhone(),
	}
	if n.Title == "" || n.Content == "" || n.Phone == "" {
		return nil, status.Error(codes.InvalidArgument, "title, content, and phone are required")
	}
	if err := s.repo.Create(n); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create note: %v", err)
	}
	return &notev1.CreateNoteResponse{Note: toPB(n)}, nil

}

func (s *Service) GetNote(ctx context.Context, req *notev1.GetNoteRequest) (*notev1.GetNoteResponse, error) {
	n, err := s.repo.Get(req.GetId())
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Error(codes.NotFound, "note not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to get note: %v", err)
	}
	return &notev1.GetNoteResponse{Note: toPB(n)}, nil
}

func (s *Service) ListNotes(ctx context.Context, req *notev1.ListNotesRequest) (*notev1.ListNotesResponse, error) {
	notes, err := s.repo.List(int(req.GetLimit()), int(req.GetOffset()))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list notes: %v", err)
	}
	out := make([]*notev1.Note, 0, len(notes))
	for i := range notes {
		out = append(out, toPB(&notes[i]))
	}
	return &notev1.ListNotesResponse{Notes: out}, nil
}

func (s *Service) UpdateNote(ctx context.Context, req *notev1.UpdateNoteRequest) (*notev1.UpdateNoteResponse, error) {
	id := req.GetId()
	if id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	existing, err := s.repo.Get(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Error(codes.NotFound, "note not found")
		}
		return nil, status.Errorf(codes.Internal, "get : %v", err)
	}
	updated := &Note{
		ID:      id,
		Title:   req.GetTitle(),
		Content: req.GetContent(),
		Phone:   req.GetPhone(),
	}
	if updated.Title == "" {
		updated.Title = existing.Title
	}

	if updated.Content == "" {
		updated.Content = existing.Content
	}
	if updated.Phone == "" {
		updated.Phone = existing.Phone
	}
	if err := s.repo.Update(updated); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update note: %v", err)
	}
	return &notev1.UpdateNoteResponse{Note: toPB(updated)}, nil
}

func (s *Service) DeleteNote(ctx context.Context, req *notev1.DeleteNoteRequest) (*notev1.DeleteNoteResponse, error) {
	if req.GetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	if err := s.repo.Delete(req.GetId()); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete note: %v", err)
	}
	return &notev1.DeleteNoteResponse{Ok: true}, nil
}
