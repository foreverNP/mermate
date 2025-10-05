package ai

type Config struct {
	AIServiceAddr string `envconfig:"ADDRESS" required:"true"`
}
