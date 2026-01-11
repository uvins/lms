package service

import (
	"context"
	"errors"
	"log"
	"strings"
	"vedy/internal/models"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	Register(ctx context.Context, phone string, email string, hashedPassword string, organisation string, firstName string, middleName string, lastName string) (models.User, error)
	ViewProfile(ctx context.Context, userId uuid.UUID) (models.User, error)
}
type UserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Register(ctx context.Context, phone string, email string, password string, organisation string, firstName string, middleName string, lastName string) (models.User, error) {
	log.Println("Registration service")
	if err := checkNotValidFields(phone, email, organisation, firstName, middleName, lastName, password); err != nil {
		log.Println("Invalid fields detected")
		return models.User{}, err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Println(err)
		return models.User{}, err
	}

	hashedPasswordString := string(hashedPassword)

	user, err := s.repo.Register(ctx, phone, email, hashedPasswordString, organisation, firstName, middleName, lastName)
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

func (s *UserService) Profile(ctx context.Context, userId uuid.UUID) (models.User, error) {
	users, err := s.repo.ViewProfile(ctx, userId)
	if err != nil {
		log.Println(err)
		return models.User{}, err
	}
	return users, nil
}

func checkNotValidFields(phone string, email string, organisation string, firstName string, middleName string, lastName string, password string) error {
	if len(phone) < 8 || phone[0] != '+' {
		return errors.New("Номер телефона должен начинаться с + и быть минимум 8 символов")
	}
	if len(email) < 4 || !strings.Contains(email, "@") {
		return errors.New("Почта должна быть миниум 4 символа, а также должен быть символ @")
	}
	if len(password) < 8 {
		return errors.New("Пароль дожен быть минимум 8 символов")
	}
	if len(organisation) == 0 {
		return errors.New("Имя организации не должно быть пустым")
	}
	if len(firstName) == 0 {
		return errors.New("Имя не должно быть пустым")
	}
	if len(lastName) == 0 {
		return errors.New("Фамилия не должна быть пустой")
	}
	if len(middleName) == 0 {
		return errors.New("Отчество не должно быть пустым")
	}

	return nil
}
