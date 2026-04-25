package di

type DI interface {
	Init() error
	Terminate() error
}
