package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib" // đăng ký driver "pgx" cho database/sql

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// Mã lỗi của PostgreSQL (SQLSTATE).
const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
)

// OpenDB mở pool kết nối PostgreSQL và kiểm tra bằng một lần ping, tối đa 5 giây.
// sql.Open chưa kết nối gì, nên không ping thì DSN sai chỉ lộ ra ở truy vấn đầu tiên.
func OpenDB(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}
	return db, nil
}

// PGStore là Store lưu trong PostgreSQL, theo schema ở migrations/.
type PGStore struct {
	db *sql.DB
}

var _ Store = (*PGStore)(nil)

// NewPGStore tạo kho trên db. Người gọi giữ quyền đóng db.
func NewPGStore(db *sql.DB) *PGStore { return &PGStore{db: db} }

func (s *PGStore) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

// isCode cho biết err là lỗi PostgreSQL có SQLSTATE code.
func isCode(err error, code string) bool {
	e, ok := errors.AsType[*pgconn.PgError](err)
	return ok && e.Code == code
}

func (s *PGStore) AddBook(ctx context.Context, b catalog.Book) (catalog.Book, error) {
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO books (isbn, title, author, year, genre, copies, available)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id`,
		b.ISBN, b.Title, b.Author, nullYear(b.Year), int(b.Genre), b.Copies, b.Available).Scan(&b.ID)
	if isCode(err, uniqueViolation) {
		return catalog.Book{}, fmt.Errorf("%w: %s", catalog.ErrDuplicate, b.ISBN)
	}
	if err != nil {
		return catalog.Book{}, fmt.Errorf("add book: %w", err)
	}
	return b, nil
}

// ImportBooks chạy một câu INSERT đã prepare cho từng sách, trong một transaction.
func (s *PGStore) ImportBooks(ctx context.Context, books []catalog.Book) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("import books: %w", err)
	}
	defer tx.Rollback() // không làm gì nếu đã Commit

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO books (isbn, title, author, year, genre, copies, available)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`)
	if err != nil {
		return fmt.Errorf("import books: %w", err)
	}
	defer stmt.Close()
	for i, b := range books {
		_, err := stmt.ExecContext(ctx, b.ISBN, b.Title, b.Author, nullYear(b.Year), int(b.Genre), b.Copies, b.Available)
		if isCode(err, uniqueViolation) {
			return fmt.Errorf("sách thứ %d: %w: %w", i, catalog.ErrDuplicate, err)
		}
		if err != nil {
			return fmt.Errorf("sách thứ %d: %w", i, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("import books: %w", err)
	}
	return nil
}

// nullYear đổi năm 0 (không rõ) thành NULL khi ghi.
func nullYear(year int) sql.Null[int] { return sql.Null[int]{V: year, Valid: year != 0} }

const bookColumns = `id, isbn, title, author, year, genre, copies, available`

// scanBook đọc một dòng có các cột bookColumns; scan là Scan của *sql.Row hoặc *sql.Rows.
func scanBook(scan func(...any) error) (b catalog.Book, err error) {
	var year sql.Null[int]
	err = scan(&b.ID, &b.ISBN, &b.Title, &b.Author, &year, &b.Genre, &b.Copies, &b.Available)
	b.Year = year.V // NULL thành 0, JSON bỏ khoá year nhờ omitzero
	return b, err
}

func (s *PGStore) GetBook(ctx context.Context, id int) (catalog.Book, error) {
	b, err := scanBook(s.db.QueryRowContext(ctx, `SELECT `+bookColumns+` FROM books WHERE id = $1`, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return catalog.Book{}, catalog.ErrNotFound
	}
	if err != nil {
		return catalog.Book{}, fmt.Errorf("get book %d: %w", id, err)
	}
	return b, nil
}

func (s *PGStore) ListBooks(ctx context.Context) ([]catalog.Book, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+bookColumns+` FROM books ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list books: %w", err)
	}
	defer rows.Close() // trả kết nối về pool kể cả khi thoát giữa chừng

	books := []catalog.Book{} // khác nil để ra JSON là []
	for rows.Next() {
		b, err := scanBook(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("list books: %w", err)
		}
		books = append(books, b)
	}
	// Next trả false cả khi hết dòng lẫn khi lỗi giữa chừng, chỉ Err phân biệt được.
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list books: %w", err)
	}
	return books, nil
}

func (s *PGStore) DeleteBook(ctx context.Context, id int) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM books WHERE id = $1`, id)
	if isCode(err, foreignKeyViolation) {
		return catalog.ErrHasLoans
	}
	if err != nil {
		return fmt.Errorf("delete book %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete book %d: %w", id, err)
	}
	if n == 0 {
		return catalog.ErrNotFound
	}
	return nil
}

func (s *PGStore) Stats(ctx context.Context) (st Stats, err error) {
	err = s.db.QueryRowContext(ctx, `
		SELECT count(*), coalesce(sum(available), 0), (SELECT count(*) FROM loans)
		FROM books`).Scan(&st.Books, &st.Available, &st.Loans)
	if err != nil {
		return Stats{}, fmt.Errorf("stats: %w", err)
	}
	return st, nil
}

// Borrow chạy trong một transaction: lỗi ở bước nào thì mọi thay đổi trước đó bị huỷ.
//
// FOR UPDATE khoá dòng tới khi transaction kết thúc. Khoá bạn đọc để hai request cùng lúc của một người
// không cùng đếm thấy 2 cuốn rồi cùng mượn; khoá sách để hai người không cùng lấy bản cuối.
// Mọi lần mượn đều khoá bạn đọc trước, sách sau nên không chờ nhau vòng tròn.
func (s *PGStore) Borrow(ctx context.Context, bookID, memberID int, at time.Time) (catalog.Loan, error) {
	loan, err := s.borrow(ctx, bookID, memberID, at)
	if err != nil {
		return catalog.Loan{}, &catalog.LoanError{Op: "borrow", MemberID: memberID, BookID: bookID, Err: err}
	}
	return loan, nil
}

func (s *PGStore) borrow(ctx context.Context, bookID, memberID int, at time.Time) (loan catalog.Loan, err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return loan, err
	}
	defer tx.Rollback() // không làm gì nếu đã Commit

	// 1. Khoá bạn đọc và sách, kiểm tra còn bản.
	err = tx.QueryRowContext(ctx, `SELECT id FROM members WHERE id = $1 FOR UPDATE`, memberID).Scan(&memberID)
	if errors.Is(err, sql.ErrNoRows) {
		return loan, fmt.Errorf("member: %w", catalog.ErrNotFound)
	}
	if err != nil {
		return loan, err
	}
	var available int
	err = tx.QueryRowContext(ctx, `SELECT available FROM books WHERE id = $1 FOR UPDATE`, bookID).Scan(&available)
	if errors.Is(err, sql.ErrNoRows) {
		return loan, catalog.ErrNotFound
	}
	if err != nil {
		return loan, err
	}
	if available == 0 {
		return loan, catalog.ErrNoCopies
	}

	// 2. Kiểm tra giới hạn mượn.
	var active int
	err = tx.QueryRowContext(ctx,
		`SELECT count(*) FROM loans WHERE member_id = $1 AND returned_at IS NULL`, memberID).Scan(&active)
	if err != nil {
		return loan, err
	}
	if active >= catalog.MaxLoans {
		return loan, catalog.ErrLimitReached
	}

	// 3. Giảm số bản. Điều kiện available > 0 vẫn giữ đúng nếu sau này bỏ FOR UPDATE ở trên.
	res, err := tx.ExecContext(ctx,
		`UPDATE books SET available = available - 1 WHERE id = $1 AND available > 0`, bookID)
	if err != nil {
		return loan, err
	}
	if n, err := res.RowsAffected(); err != nil {
		return loan, err
	} else if n == 0 {
		return loan, catalog.ErrNoCopies
	}

	// 4. Tạo phiếu.
	loan = catalog.Loan{BookID: bookID, MemberID: memberID, BorrowedAt: at, DueAt: catalog.DueDate(at)}
	err = tx.QueryRowContext(ctx, `
		INSERT INTO loans (book_id, member_id, borrowed_at, due_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id`,
		loan.BookID, loan.MemberID, loan.BorrowedAt, loan.DueAt).Scan(&loan.ID)
	if err != nil {
		return loan, err
	}
	return loan, tx.Commit()
}
