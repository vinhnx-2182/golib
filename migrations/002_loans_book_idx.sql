-- Tìm phiếu theo sách: khoá ngoại không tự tạo index, thiếu thì mỗi lần xoá sách phải quét cả bảng loans.
CREATE INDEX loans_book_idx ON loans (book_id);
