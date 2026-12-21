package infrastructure

type Console interface {
	Read(buffer []byte) (int, error)
	Write(data []byte) (int, error)
	Resize(columns, rows int) error
	Close() error
}
