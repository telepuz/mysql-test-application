package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

const (
	CREATE_TABLE_DDL_SQL = `CREATE TABLE IF NOT EXISTS test_table(
    id int unsigned AUTO_INCREMENT PRIMARY KEY,
    date DATETIME(3)) ENGINE=InnoDB;`
	READ_SQL          = `SELECT date FROM test_table ORDER BY id DESC LIMIT 1`
	WRITE_SQL         = `INSERT INTO test_table(date) VALUES(?)`
	GET_NODE_NAME_SQL = `SELECT @@HOSTNAME`
)

type Mysql struct {
	Name string
	db   *sql.DB
}

func New(name, host, port, user, password, dbname string) (*Mysql, error) {
	db, err := sql.Open(
		"mysql",
		fmt.Sprintf(
			"%s:%s@(%s:%s)/%s",
			user,
			password,
			host,
			port,
			dbname,
		))
	if err != nil {
		return nil, fmt.Errorf("mysql.New: %v", err)
	}
	db.SetConnMaxLifetime(30 * time.Second)
	db.SetConnMaxIdleTime(10 * time.Second)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)
	return &Mysql{
		Name: name,
		db:   db,
	}, nil
}

func (m *Mysql) Init() error {
	res := m.db.QueryRow(CREATE_TABLE_DDL_SQL)
	err := res.Err()
	if err != nil {
		return fmt.Errorf("mysql.Init: %v", err)
	}
	return nil
}

func (m *Mysql) Read(ctx context.Context) (string, error) {
	ctxTimeout, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var date string
	res := m.db.QueryRowContext(ctxTimeout, READ_SQL)
	err := res.Scan(&date)
	if err != nil {
		return "", fmt.Errorf("mysql.Read: %v", err)
	}
	hostname, err := m.getHostName(ctxTimeout)
	if err != nil {
		return "", fmt.Errorf("mysql.Read: %v", err)
	}
	return fmt.Sprintf(
		"Host: %s, Read: %v",
		hostname,
		date,
	), nil
}

func (m *Mysql) Write(ctx context.Context) (string, error) {
	ctxTimeout, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	date := time.Now().Format("2006-01-02 15:04:05.000")
	res := m.db.QueryRowContext(ctxTimeout, WRITE_SQL, date)
	err := res.Err()
	if err != nil {
		return "", fmt.Errorf("mysql.Write: %v", err)
	}
	hostname, err := m.getHostName(ctxTimeout)
	if err != nil {
		return "", fmt.Errorf("mysql.Write: %v", err)
	}
	return fmt.Sprintf(
		"Host: %s, Write: %v",
		hostname,
		date,
	), nil
}

func (m *Mysql) getHostName(ctx context.Context) (string, error) {
	var hostname string
	res := m.db.QueryRowContext(ctx, GET_NODE_NAME_SQL)
	err := res.Scan(&hostname)
	if err != nil {
		return "", fmt.Errorf("mysql.getHostName: %v", err)
	}
	return hostname, nil
}
