package main

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	app.Get("/autorun/on", func(c *fiber.Ctx) error {
		AutoRunEnable()
		return c.SendString("Autorun is on")
	})

	app.Get("/autorun/off", func(c *fiber.Ctx) error {
		AutoRunDisable()
		return c.SendString("Autorun is off")
	})

	app.Get("/wifi/on", func(c *fiber.Ctx) error {
		wifiOnOff(true)
		return c.SendString("Wifi is on")
	})

	app.Get("/wifi/off", func(c *fiber.Ctx) error {
		wifiOnOff(false)
		return c.SendString("Wifi is off")
	})

	app.Get("/screenshot", func(c *fiber.Ctx) error {
		takeScreenshot()
		return c.SendString("Screenshot taken")
	})

	app.Get("/screenshot/base64", func(c *fiber.Ctx) error {
		base64Img, err := takeScreenshotBase64()
		if err != nil {
			log.Printf("Screenshot base64 hatası: %v", err)
			return c.Status(500).SendString("Screenshot alınamadı")
		}
		return c.JSON(fiber.Map{"image": base64Img})
	})

	app.Get("/sound/mute", func(c *fiber.Ctx) error {
		muteSound()
		return c.SendString("Sound muted")
	})

	app.Get("/sound/unmute", func(c *fiber.Ctx) error {
		unmuteSound()
		return c.SendString("Sound unmuted")
	})

	app.Get("/system/info", func(c *fiber.Ctx) error {
		info := getSystemInfo()
		return c.JSON(info)
	})

	app.Get("/files/list", func(c *fiber.Ctx) error {
		path := c.Query("path", "/tmp")
		files, err := listFiles(path)
		if err != nil {
			log.Printf("Dosya listesi hatası: %v", err)
			return c.Status(403).SendString("Erişim reddedildi veya hata")
		}
		return c.JSON(files)
	})

	fmt.Println("Server is running on port 3000")
	app.Listen(":3000")
}
