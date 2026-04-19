package service

import (
	"errors"
	"practice-8/repository"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestRegisterUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)
	user := &repository.User{ID: 2, Name: "Test User"}

	t.Run("User already exists", func(t *testing.T) {
		mockRepo.EXPECT().GetByEmail("test@test.com").Return(user, nil)
		err := userService.RegisterUser(user, "test@test.com")
		assert.EqualError(t, err, "user with this email already exists")
	})

	t.Run("New User Success", func(t *testing.T) {
		mockRepo.EXPECT().GetByEmail("new@test.com").Return(nil, errors.New("not found"))
		mockRepo.EXPECT().CreateUser(user).Return(nil)
		err := userService.RegisterUser(user, "new@test.com")
		assert.NoError(t, err)
	})

	t.Run("Repository error on CreateUser", func(t *testing.T) {
		mockRepo.EXPECT().GetByEmail("new@test.com").Return(nil, errors.New("not found"))
		mockRepo.EXPECT().CreateUser(user).Return(errors.New("db error"))
		err := userService.RegisterUser(user, "new@test.com")
		assert.EqualError(t, err, "db error")
	})
}

func TestUpdateUserName(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)
	user := &repository.User{ID: 1, Name: "Old Name"}

	t.Run("Empty name", func(t *testing.T) {
		err := userService.UpdateUserName(1, "")
		assert.EqualError(t, err, "name cannot be empty")
	})

	t.Run("User not found", func(t *testing.T) {
		mockRepo.EXPECT().GetUserByID(99).Return(nil, errors.New("not found"))
		err := userService.UpdateUserName(99, "New Name")
		assert.EqualError(t, err, "not found")
	})

	t.Run("Successful update", func(t *testing.T) {
		mockRepo.EXPECT().GetUserByID(1).Return(user, nil)
		mockRepo.EXPECT().UpdateUser(gomock.Any()).DoAndReturn(func(u *repository.User) error {
			assert.Equal(t, "New Name", u.Name)
			return nil
		})
		err := userService.UpdateUserName(1, "New Name")
		assert.NoError(t, err)
	})

	t.Run("UpdateUser Fails", func(t *testing.T) {
		mockRepo.EXPECT().GetUserByID(1).Return(user, nil)
		mockRepo.EXPECT().UpdateUser(gomock.Any()).Return(errors.New("update failed"))
		err := userService.UpdateUserName(1, "Fail Name")
		assert.EqualError(t, err, "update failed")
	})
}

func TestDeleteUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)

	t.Run("Attempt to delete admin", func(t *testing.T) {
		err := userService.DeleteUser(1)
		assert.EqualError(t, err, "it is not allowed to delete admin user")
	})

	t.Run("Successful delete", func(t *testing.T) {
		mockRepo.EXPECT().DeleteUser(2).Return(nil)
		err := userService.DeleteUser(2)
		assert.NoError(t, err)
	})

	t.Run("Repository Error", func(t *testing.T) {
		mockRepo.EXPECT().DeleteUser(3).Return(errors.New("db error"))
		err := userService.DeleteUser(3)
		assert.EqualError(t, err, "db error")
	})
}
