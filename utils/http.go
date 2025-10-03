package utils

func IsSuccessfulStatusCode(statusCode int) bool {
	return 200 <= statusCode && statusCode < 300
}
