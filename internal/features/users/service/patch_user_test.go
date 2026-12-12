package users_service

import (
	"context"
	"testing"

	"github.com/MrLaplace19/ToDoList/internal/core/domain"
	core_errors "github.com/MrLaplace19/ToDoList/internal/core/errors"
)

type patchUserRepository struct {
	UsersRepository
	cached  domain.User
	current domain.User
}

func (r patchUserRepository) GetUser(context.Context, int) (domain.User, error) {
	return r.cached, nil
}

func (r patchUserRepository) GetUserForPatch(context.Context, int) (domain.User, error) {
	return r.current, nil
}

func (r patchUserRepository) PatchUser(_ context.Context, _ int, user domain.User) (domain.User, error) {
	if user.Version != r.current.Version {
		return domain.User{}, core_errors.ErrConflict
	}
	user.Version++
	return user, nil
}

func TestPatchUserUsesCurrentVersion(t *testing.T) {
	repository := patchUserRepository{
		cached:  domain.NewUser("Old name", nil, 1, 1),
		current: domain.NewUser("Current name", nil, 1, 2),
	}
	number := "+12345678901"
	patch := domain.NewUserPatch(domain.Nullable[string]{}, domain.Nullable[string]{Set: true, Value: &number})
	user, err := NewUserService(repository).PatchUser(context.Background(), 1, patch)
	if err != nil {
		t.Fatal(err)
	}
	if user.Version != 3 || user.FullName != "Current name" || user.PhoneNumber == nil || *user.PhoneNumber != number {
		t.Fatalf("unexpected patched user: %+v", user)
	}
}
