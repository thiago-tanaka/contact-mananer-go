package cmd

import "contact-manager/internal/repository"

func getRepository() (repository.Repository, error) {
	return repository.NewSQLite("")
}
