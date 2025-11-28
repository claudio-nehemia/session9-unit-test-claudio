package handler

import (
	"errors"
	"session-9/model"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockStudentService adalah mock untuk StudentService interface
type MockStudentService struct {
	mock.Mock
}

func (m *MockStudentService) GetAll() ([]model.Student, error) {
	args := m.Called()
	return args.Get(0).([]model.Student), args.Error(1)
}

func (m *MockStudentService) GetByID(id int) (*model.Student, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Student), args.Error(1)
}

func (m *MockStudentService) Create(student model.Student) (model.Student, error) {
	args := m.Called(student)
	return args.Get(0).(model.Student), args.Error(1)
}

func (m *MockStudentService) Update(id int, student model.Student) (model.Student, error) {
	args := m.Called(id, student)
	return args.Get(0).(model.Student), args.Error(1)
}

func (m *MockStudentService) Delete(id int) error {
	args := m.Called(id)
	return args.Error(0)
}

// Test NewStudentHandler
func TestNewStudentHandler(t *testing.T) {
	mockSvc := new(MockStudentService)
	handler := NewStudentHandler(mockSvc)

	assert.NotNil(t, handler)
	assert.Equal(t, mockSvc, handler.Svc)
}

// Test ListStudents - Success with students
func TestStudentHandler_ListStudents_Success(t *testing.T) {
	mockSvc := new(MockStudentService)
	handler := NewStudentHandler(mockSvc)

	students := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 2, Name: "Siti", Age: 22},
	}
	mockSvc.On("GetAll").Return(students, nil).Once()

	result, err := handler.ListStudents()

	assert.NoError(t, err)
	assert.Contains(t, result, "Students:")
	assert.Contains(t, result, "1: Andi (21)")
	assert.Contains(t, result, "2: Siti (22)")
	mockSvc.AssertExpectations(t)
}

// Test ListStudents - Empty list
func TestStudentHandler_ListStudents_Empty(t *testing.T) {
	mockSvc := new(MockStudentService)
	handler := NewStudentHandler(mockSvc)

	mockSvc.On("GetAll").Return([]model.Student{}, nil).Once()

	result, err := handler.ListStudents()

	assert.NoError(t, err)
	assert.Equal(t, "No students found.\n", result)
	mockSvc.AssertExpectations(t)
}

// Test ListStudents - Error
func TestStudentHandler_ListStudents_Error(t *testing.T) {
	mockSvc := new(MockStudentService)
	handler := NewStudentHandler(mockSvc)

	expectedErr := errors.New("database error")
	mockSvc.On("GetAll").Return([]model.Student{}, expectedErr).Once()

	result, err := handler.ListStudents()

	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
	assert.Empty(t, result)
	mockSvc.AssertExpectations(t)
}

// Test CreateStudent - Success
func TestStudentHandler_CreateStudent_Success(t *testing.T) {
	mockSvc := new(MockStudentService)
	handler := NewStudentHandler(mockSvc)

	inputStudent := model.Student{Name: "Budi", Age: 20}
	createdStudent := model.Student{ID: 1, Name: "Budi", Age: 20}
	
	mockSvc.On("Create", inputStudent).Return(createdStudent, nil).Once()

	result, err := handler.CreateStudent("Budi", 20)

	assert.NoError(t, err)
	assert.Contains(t, result, "Student created:")
	assert.Contains(t, result, "ID=1")
	assert.Contains(t, result, "Name=Budi")
	assert.Contains(t, result, "Age=20")
	mockSvc.AssertExpectations(t)
}

// Test CreateStudent - Error
func TestStudentHandler_CreateStudent_Error(t *testing.T) {
	mockSvc := new(MockStudentService)
	handler := NewStudentHandler(mockSvc)

	inputStudent := model.Student{Name: "Budi", Age: 20}
	expectedErr := errors.New("save error")
	
	mockSvc.On("Create", inputStudent).Return(model.Student{}, expectedErr).Once()

	result, err := handler.CreateStudent("Budi", 20)

	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
	assert.Empty(t, result)
	mockSvc.AssertExpectations(t)
}