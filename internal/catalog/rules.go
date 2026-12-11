package catalog

// Genre là thể loại của đầu sách.
type Genre int

const (
	Fiction Genre = iota
	Science
	History
	Tech
)

// Quy tắc nghiệp vụ của thư viện (hồ sơ mục 2.5).
const (
	MaxLoans      = 3       // số sách tối đa một bạn đọc mượn cùng lúc
	LoanDays      = 14      // hạn trả, tính theo ngày
	LateFeePerDay = 5_000   // phí trễ hạn mỗi ngày (đồng)
	MaxLateFee    = 100_000 // trần phí trễ hạn (đồng)
)
