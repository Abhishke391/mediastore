package storage

type Storage interface {
	Save(filname string, data []byte) (string, error) 
	Get(filename string) ([]byte, error)
	Delete(filename string) error
	Exists(filename string) bool
	GetBasePath() string
}