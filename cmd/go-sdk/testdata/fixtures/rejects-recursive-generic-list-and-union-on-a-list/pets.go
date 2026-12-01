package petstore

type Tree []Tree

type Chain[T any] []Chain[T]

type Pet struct {
	Name     string     `json:"name" bidirekt:"field"`
	Breeders Tree       `json:"breeders" bidirekt:"field union={kennel: Pet}"`
	Chain    Chain[int] `json:"chain" bidirekt:"field"`
}
