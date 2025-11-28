package service

import (
	"session-9/model"
	"session-9/repository"
	"session-9/utils"
	"testing"

	"github.com/stretchr/testify/assert"
)

func newTestService() (*StudentService, *repository.MockStudentRepository) {
	mockRepo := new(repository.MockStudentRepository)
	service := NewStudentService(mockRepo)
	return service, mockRepo
}

// Test GetByID - Found
func TestStudentService_GetByID_Found(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 2, Name: "Siti", Age: 22},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()

	st, err := svc.GetByID(2)
	
	assert.NoError(t, err)
	assert.NotNil(t, st)
	assert.Equal(t, "Siti", st.Name)
	assert.Equal(t, 2, st.ID)
	assert.Equal(t, 22, st.Age)
	repo.AssertExpectations(t)
}

// Test GetByID - Not Found
func TestStudentService_GetByID_NotFound(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 2, Name: "Siti", Age: 22},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()

	_, err := svc.GetByID(999)

	assert.Error(t, err)
	assert.Equal(t, utils.ErrNotFound, err)
	repo.AssertExpectations(t)
}

// Test GetByID - File Error
func TestStudentService_GetByID_FileError(t *testing.T) {
	svc, repo := newTestService()
	repo.On("GetAll").Return([]model.Student{}, utils.ErrFile).Once()

	_, err := svc.GetByID(1)
	
	assert.Error(t, err)
	assert.Equal(t, utils.ErrFile, err)
	repo.AssertExpectations(t)
}

// Test GetAll - Success
func TestStudentService_GetAll_Success(t *testing.T) {
	expected := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 2, Name: "Siti", Age: 22},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(expected, nil).Once()

	students, err := svc.GetAll()

	assert.NoError(t, err)
	assert.Len(t, students, 2)
	assert.Equal(t, expected, students)
	repo.AssertExpectations(t)
}

// Test GetAll - Error
func TestStudentService_GetAll_Error(t *testing.T) {
	svc, repo := newTestService()
	repo.On("GetAll").Return([]model.Student{}, utils.ErrFile).Once()

	students, err := svc.GetAll()

	assert.Error(t, err)
	assert.Equal(t, utils.ErrFile, err)
	assert.Empty(t, students)
	repo.AssertExpectations(t)
}

// Test Create - Success
func TestStudentService_Create_Success(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()
	repo.On("SaveAll").Return(nil).Once()

	newStudent := model.Student{Name: "Budi", Age: 20}
	created, err := svc.Create(newStudent)

	assert.NoError(t, err)
	assert.Equal(t, 2, created.ID)
	assert.Equal(t, "Budi", created.Name)
	assert.Equal(t, 20, created.Age)
	repo.AssertExpectations(t)
}

// Test Create - Empty List
func TestStudentService_Create_EmptyList(t *testing.T) {
	svc, repo := newTestService()
	repo.On("GetAll").Return([]model.Student{}, nil).Once()
	repo.On("SaveAll").Return(nil).Once()

	newStudent := model.Student{Name: "First", Age: 25}
	created, err := svc.Create(newStudent)

	assert.NoError(t, err)
	assert.Equal(t, 1, created.ID)
	assert.Equal(t, "First", created.Name)
	repo.AssertExpectations(t)
}

// Test Create - GetAll Error
func TestStudentService_Create_GetAllError(t *testing.T) {
	svc, repo := newTestService()
	repo.On("GetAll").Return([]model.Student{}, utils.ErrFile).Once()

	newStudent := model.Student{Name: "Budi", Age: 20}
	_, err := svc.Create(newStudent)

	assert.Error(t, err)
	assert.Equal(t, utils.ErrFile, err)
	repo.AssertExpectations(t)
}

// Test Create - SaveAll Error
func TestStudentService_Create_SaveAllError(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()
	repo.On("SaveAll").Return(utils.ErrFile).Once()

	newStudent := model.Student{Name: "Budi", Age: 20}
	_, err := svc.Create(newStudent)

	assert.Error(t, err)
	assert.Equal(t, utils.ErrFile, err)
	repo.AssertExpectations(t)
}

// Test Update - Success
func TestStudentService_Update_Success(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 2, Name: "Siti", Age: 22},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()
	repo.On("SaveAll").Return(nil).Once()

	updateData := model.Student{Name: "Siti Updated", Age: 23}
	updated, err := svc.Update(2, updateData)

	assert.NoError(t, err)
	assert.Equal(t, 2, updated.ID)
	assert.Equal(t, "Siti Updated", updated.Name)
	assert.Equal(t, 23, updated.Age)
	repo.AssertExpectations(t)
}

// Test Update - Not Found
func TestStudentService_Update_NotFound(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()

	updateData := model.Student{Name: "Not Exist", Age: 25}
	_, err := svc.Update(999, updateData)

	assert.Error(t, err)
	assert.Equal(t, utils.ErrNotFound, err)
	repo.AssertExpectations(t)
}

// Test Update - GetAll Error
func TestStudentService_Update_GetAllError(t *testing.T) {
	svc, repo := newTestService()
	repo.On("GetAll").Return([]model.Student{}, utils.ErrFile).Once()

	updateData := model.Student{Name: "Test", Age: 25}
	_, err := svc.Update(1, updateData)

	assert.Error(t, err)
	assert.Equal(t, utils.ErrFile, err)
	repo.AssertExpectations(t)
}

// Test Update - SaveAll Error
func TestStudentService_Update_SaveAllError(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()
	repo.On("SaveAll").Return(utils.ErrFile).Once()

	updateData := model.Student{Name: "Andi Updated", Age: 22}
	_, err := svc.Update(1, updateData)

	assert.Error(t, err)
	assert.Equal(t, utils.ErrFile, err)
	repo.AssertExpectations(t)
}

// Test Delete - Success
func TestStudentService_Delete_Success(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 2, Name: "Siti", Age: 22},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()
	repo.On("SaveAll").Return(nil).Once()

	err := svc.Delete(1)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

// Test Delete - Not Found
func TestStudentService_Delete_NotFound(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()

	err := svc.Delete(999)

	assert.Error(t, err)
	assert.Equal(t, utils.ErrNotFound, err)
	repo.AssertExpectations(t)
}

// Test Delete - GetAll Error
func TestStudentService_Delete_GetAllError(t *testing.T) {
	svc, repo := newTestService()
	repo.On("GetAll").Return([]model.Student{}, utils.ErrFile).Once()

	err := svc.Delete(1)

	assert.Error(t, err)
	assert.Equal(t, utils.ErrFile, err)
	repo.AssertExpectations(t)
}

// Test Delete - SaveAll Error
func TestStudentService_Delete_SaveAllError(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()
	repo.On("SaveAll").Return(utils.ErrFile).Once()

	err := svc.Delete(1)

	assert.Error(t, err)
	assert.Equal(t, utils.ErrFile, err)
	repo.AssertExpectations(t)
}