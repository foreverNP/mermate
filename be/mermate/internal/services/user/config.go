package user

type Config struct {
	BcryptCost int `envconfig:"BCRYPT_COST" default:"10"`
}
