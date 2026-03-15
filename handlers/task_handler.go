package handlers

import (
	"strconv"

	"stability-test-task-api/models"
	"stability-test-task-api/store"

	"github.com/gofiber/fiber/v2"
)

func GetTasks(c *fiber.Ctx) error {
	tasks := store.GetAllTasks()
	return c.Status(fiber.StatusOK).JSON(tasks)
}

func GetTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	id, err := strconv.Atoi(idParam)
	// menambahkan invalid id jika id bukan anggka
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid id",
		})
	}

	task := store.GetTaskByID(id)

	if task == nil {
		// memperbaiki status jika data tidak ditemukan, karena sebelumnya masih menggunakan status 200 yang seharusnya 404 (not found)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(task)
}

func CreateTask(c *fiber.Ctx) error {
	var task models.Task

	if err := c.BodyParser(&task); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	// memberikan validasi input agar user tidak bisa membuat data dengan title yang kosong karena sebelumnya masih bisa membuat data dengan title kosong yang seharusnya tidak valid
	if task.Title == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "title is required",
		})
	}

	task = store.AddTask(task)

	return c.Status(fiber.StatusCreated).JSON(task)
}

// menambahkan fungsi update task
func UpdateTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid id",
		})
	}

	var updatedTask models.Task
	if err := c.BodyParser(&updatedTask); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if updatedTask.Title == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "title is required",
		})
	}

	task := store.GetTaskByID(id)
	if task == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	task.Title = updatedTask.Title
	task.Done = updatedTask.Done

	return c.Status(fiber.StatusOK).JSON(task)

}

func DeleteTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	id, err := strconv.Atoi(idParam)
	// menambahkan validasi jika id tidan valid (bukan angka)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid id",
		})
	}

	task := store.GetTaskByID(id)

	if task == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	store.DeleteTask(id)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "deleted successfully",
	})
}
