package state

import (
	"database/sql"
	"fmt"

	"github.com/remnikmart/chirpy/internal/database"
)

type State struct {
	dbUrl string
	db    *sql.DB
	cur   *database.Queries
	// ctx   context.Context
}

func NewState(dbUrl string) (*State, error) {
	res := &State{dbUrl: dbUrl}
	var err error
	_, err = res.getQueries()
	if err != nil {
		return nil, err
	}
	// res.ctx = context.Background()
	return res, nil
}

func (s *State) getQueries() (*database.Queries, error) {
	var err error
	if s.db == nil {
		s.db, err = sql.Open("postgres", s.dbUrl)
		if err != nil {
			return nil, fmt.Errorf("can't open postgres connection %s\n%w", s.dbUrl, err)
		}
	}
	if s.cur == nil {
		s.cur = database.New(s.db)
	}
	return s.cur, nil
}
