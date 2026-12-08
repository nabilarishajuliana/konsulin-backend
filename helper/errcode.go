package helper
// Kumpulan konstanta error code yang dipakai seluruh service. Memakai konstanta
// mencegah kesalahan ketik dan memudahkan client menangani error secara spesifik.
const (
	CodeUnauthorized     = "UNAUTHORIZED"
	CodeForbidden        = "FORBIDDEN"
	CodeNotFound         = "NOT_FOUND"
	CodeValidation       = "VALIDATION_ERROR"
	CodeSlotFull         = "SLOT_FULL"
	CodeAlreadyBooked    = "ALREADY_BOOKED"
	CodeNotBooked        = "NOT_BOOKED"
	CodeVersionConflict  = "VERSION_CONFLICT"
	CodeQuotaBelowBooked = "QUOTA_BELOW_BOOKED"
	CodeBookingLimit     = "BOOKING_LIMIT_EXCEEDED"
	CodeSlotClosed       = "SLOT_CLOSED"
	CodeInternal         = "INTERNAL"
)
