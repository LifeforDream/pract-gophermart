package option

type Func[T any] func(*T)

func Apply[T any](target *T, opts ...Func[T]) {
	for _, opt := range opts {
		opt(target)
	}
}
