package helper

import "github.com/gofiber/fiber/v2"
// Success mengirim response sukses dengan bentuk standar {success, message, data}.
// Dipakai seluruh endpoint untuk menjaga konsistensi body response.
func Success(c *fiber.Ctx, status int, message string, data any) error {
	return c.Status(status).JSON(fiber.Map{
		"success": true,
		"message": message,
		"data":    data,
	})
}
// Fail mengirim response gagal dengan code konstan dari helper/errcode.go.
func Fail(c *fiber.Ctx, status int, code, message string) error {
	return c.Status(status).JSON(fiber.Map{
		"success": false,
		"code":    code,
		"message": message,
	})
}
// ErrorResponse untuk kegagalan validasi dengan rincian error per field.
func ErrorResponse(c *fiber.Ctx, status int, code, message string, errs map[string]string) error {
	return c.Status(status).JSON(fiber.Map{
		"success": false,
		"code":    code,
		"message": message,
		"errors":  errs,
	})
}
