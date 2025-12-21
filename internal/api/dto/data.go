package dto

type Data[T any] struct {
	Data T `json:"data"`
}
