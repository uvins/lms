package postgres

import (
	"context"
	"fmt"
	"vedy/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(config config.Config) (*pgxpool.Pool, error) {
	connUrl := fmt.Sprintf("postgres://%v:%v@%v:%v/%v?sslmode=disable", config.DatabaseConfig.User, config.DatabaseConfig.Password, config.DatabaseConfig.Host, config.DatabaseConfig.Port, config.DatabaseConfig.DbName)

	pool, err := pgxpool.New(context.Background(), connUrl)
	if err != nil {
		return nil, err
	}

	if err = pool.Ping(context.Background()); err != nil {
		return nil, err
	}

	return pool, nil
}
