package handler

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/go-playground/validator/v10"

	"user/db/sqlc"
	"user/internal/service"
)

type UserHandler struct {
	Q *sqlc.Queries
	V *validator.Validate
}

func NewUserHandler(q *sqlc.Queries) *UserHandler {
	return &UserHandler{
		Q: q,
		V: validator.New(),
	}
}

// POST /users
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req struct {
		Name string `json:"name" validate:"required"`
		DOB  string `json:"dob" validate:"required"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(err.Error())
	}

	if err := h.V.Struct(req); err != nil {
		return c.Status(400).JSON(err.Error())
	}

	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return c.Status(400).JSON("dob must be YYYY-MM-DD")
	}

	result, err := h.Q.CreateUser(c.Context(), sqlc.CreateUserParams{
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		return c.Status(500).JSON(err.Error())
	}

	id, _ := result.LastInsertId()

	return c.JSON(fiber.Map{
		"id":   id,
		"name": req.Name,
		"dob":  req.DOB,
	})
}

// GET /users
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	users, err := h.Q.ListUsers(c.Context())
	if err != nil {
		return c.Status(500).JSON(err.Error())
	}

	resp := make([]fiber.Map, 0)
	for _, u := range users {
		resp = append(resp, fiber.Map{
			"id":   u.ID,
			"name": u.Name,
			"dob":  u.Dob.Format("2006-01-02"),
			"age":  service.CalculateAge(u.Dob),
		})
	}

	return c.JSON(resp)
}

// GET /users/:id
func (h *UserHandler) GetUserByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON("invalid id")
	}

	u, err := h.Q.GetUserByID(c.Context(), int32(id))
	if err != nil {
		return c.Status(404).JSON("user not found")
	}

	return c.JSON(fiber.Map{
		"id":   u.ID,
		"name": u.Name,
		"dob":  u.Dob.Format("2006-01-02"),
		"age":  service.CalculateAge(u.Dob),
	})
}
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON("invalid user id")
	}

	var req struct {
		Name string `json:"name" validate:"required"`
		DOB  string `json:"dob" validate:"required"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(err.Error())
	}

	if err := h.V.Struct(req); err != nil {
		return c.Status(400).JSON(err.Error())
	}

	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return c.Status(400).JSON("dob must be YYYY-MM-DD")
	}

	err = h.Q.UpdateUser(c.Context(), sqlc.UpdateUserParams{
		ID:   int32(id),
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		return c.Status(500).JSON("update failed")
	}

	return c.JSON(fiber.Map{
		"id":   id,
		"name": req.Name,
		"dob":  req.DOB,
	})
}

//
// DELETE /users/:id
//
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON("invalid user id")
	}

	err = h.Q.DeleteUser(c.Context(), int32(id))
	if err != nil {
		return c.Status(500).JSON("delete failed")
	}

	return c.SendStatus(fiber.StatusNoContent) // 204
}
