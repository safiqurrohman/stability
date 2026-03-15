# Stability Team Technical Test

This repository contains a simple Task Manager API built with Go and Fiber.
Your task is to improve the stability and correctness of this system.

## Setup

Install dependencies:
go mod tidy

Run the server:
go run main.go

Server will run at:
http://localhost:3000

## Available Endpoints

GET /tasks  
GET /tasks/:id  
POST /tasks  
DELETE /tasks/:id

## Your Tasks

1. Run the project
2. Identify issues or bugs
3. Fix the issues
4. Add one improvement to the project

Examples of improvements:
- input validation
- better error handling
- improved API responses
- code refactoring

## Submission

Submit a GitHub repository containing:
- your updated code
- a README explaining:
  - what issues you found
  - how you fixed them
  - what improvement you added

  ## 1. Issues Found
      - Incorrect HTTP status code when task was not found (returned 200 instead of 404).
      - Missing validation for invalid task ID.
      - Missing validation for empty task title.
      - Pointer bug in the task lookup function.
      - Delete loop did not stop after deleting a task.
      - Inconsistent HTTP response codes.
  ## 2. Fixes Implemented
      - Added proper HTTP status codes (400, 404, 200, 204)
      - Implemented validation for invalid ID input
      - Added validation to prevent creating tasks with empty titles
      - Fixed pointer bug in GetTaskByID
      - Improved delete logic to stop looping after deletion
      - Improved delete logic to stop looping after deletion
  ## 3. Improvement Add
      update task endpoint
      - Add put : /tasks/:id endpoint to update tasks