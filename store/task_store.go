package store

import (
	"stability-test-task-api/models"
)

var Tasks = []models.Task{
	{ID: 1, Title: "Learn Go", Done: false},
	{ID: 2, Title: "Build API", Done: false},
}

func GetAllTasks() []models.Task {
	return Tasks
}

func GetTaskByID(id int) *models.Task {
	// memperbaiki pointer looping
	for i := range Tasks {
		if Tasks[i].ID == id {
			return &Tasks[i]
		}
	}
	return nil
}

func AddTask(task models.Task) models.Task {
	// menambahkan logika untuk generate id otomatis ketika data dibuat
	if len(Tasks) == 0 {
		task.ID = 1
	} else {
		lastTask := Tasks[len(Tasks)-1]
		task.ID = lastTask.ID + 1
	}
	Tasks = append(Tasks, task)
	return task
}

func DeleteTask(id int) {
	// memperbaiki looping untuk berhenti looping ketika data yang ingin di hapus sudah ditemukan
	for i, t := range Tasks {
		// fmt.Println("Loop", t.ID)
		if t.ID == id {
			// fmt.Println("Delete", t.ID)
			Tasks = append(Tasks[:i], Tasks[i+1:]...)
			return

		}
	}
}
