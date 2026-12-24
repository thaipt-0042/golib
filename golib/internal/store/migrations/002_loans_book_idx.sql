-- 002_loans_book_idx.sql: tra phiếu theo sách nhanh hơn
CREATE INDEX loans_book ON loans (book_id);
