package mapper

// MapSlice — универсальный маппер «слайс T → слайс U».
// fn получает указатель на элемент, чтобы не копировать крупные структуры.
func MapSlice[T any, U any](src []T, fn func(*T) *U) []U {
	dst := make([]U, len(src))
	for i := range src {
		dst[i] = *fn(&src[i])
	}
	return dst
}