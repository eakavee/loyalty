package utils

func MapEnrollmentSource(source string) string {
	switch source {
	case "LOYALTY_APP":
		return "Loyalty App"
	case "BACK_OFFICE":
		return "BACK_OFFICE"
	case "POS":
		return "POS"
	case "MPOS":
		return "MPOS"
	case "KIOSK":
		return "Kiosk"
	case "CDS":
		return "CDS"
	case "ONLINE_STORE":
		return "Online Store"
	default:
		return source
	}
}
