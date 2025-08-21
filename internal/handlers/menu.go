package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go-resto/database"
	"go-resto/internal/models"
)

func CreateMenu(c *fiber.Ctx) error {
	var body models.Menu
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
	}
	if err := database.DB.Create(&body).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create menu"})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": body})
}

func GetMenus(c *fiber.Ctx) error {
	var menus []models.Menu
	if err := database.DB.Find(&menus).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch menus"})
	}
	return c.JSON(fiber.Map{"data": menus})
}

func GetMenu(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}

	var menu models.Menu
	if err := database.DB.First(&menu, uint(id)).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "menu not found"})
	}
	return c.JSON(fiber.Map{"data": menu})
}

func UpdateMenu(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}

	var body models.Menu
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
	}

	var menu models.Menu
	if err := database.DB.First(&menu, uint(id)).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "menu not found"})
	}

	menu.Name = body.Name
	menu.Description = body.Description
	menu.Price = body.Price

	if err := database.DB.Save(&menu).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update menu"})
	}
	return c.JSON(fiber.Map{"data": menu})
}

func DeleteMenu(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}

	if err := database.DB.Delete(&models.Menu{}, uint(id)).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete menu"})
	}
	return c.JSON(fiber.Map{"message": "deleted"})
}
