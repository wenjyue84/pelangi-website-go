package db

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
)

// flakyDriver fails its first Exec, then succeeds. No real database is used.
type flakyDriver struct{ execs int }

func (d *flakyDriver) Open(string) (driver.Conn, error) { return &flakyConn{d}, nil }

type flakyConn struct{ d *flakyDriver }

func (c *flakyConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not used") }
func (c *flakyConn) Close() error                        { return nil }
func (c *flakyConn) Begin() (driver.Tx, error)           { return nil, errors.New("not used") }
func (c *flakyConn) ExecContext(context.Context, string, []driver.NamedValue) (driver.Result, error) {
	c.d.execs++
	if c.d.execs == 1 {
		return nil, errors.New("database blip")
	}
	return driver.RowsAffected(0), nil
}

// One failed or cancelled first request must not disable comments until restart.
func TestEnsureCommentsRetriesAfterFailure(t *testing.T) {
	d := &flakyDriver{}
	sql.Register("flaky", d)
	fake, err := sql.Open("flaky", "")
	if err != nil {
		t.Fatal(err)
	}
	defer fake.Close()
	once.Do(func() {})
	pool, initErr = fake, nil

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := EnsureComments(cancelled); err == nil {
		t.Fatal("first call: expected the simulated failure")
	}
	if err := EnsureComments(context.Background()); err != nil {
		t.Fatalf("second call still fails: %v", err)
	}
	if d.execs != 2 {
		t.Fatalf("setup ran %d times, want 2 (a visitor disconnect must not abort it)", d.execs)
	}
	if err := EnsureComments(context.Background()); err != nil || d.execs != 2 {
		t.Fatalf("after success setup must not run again: execs=%d err=%v", d.execs, err)
	}
}
