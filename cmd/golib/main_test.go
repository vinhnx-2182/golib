package main

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestRun(t *testing.T) {
	fixNow(t)
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{
			name: "kịch bản kiểm chứng: list sau quit bị bỏ qua",
			in:   "borrow 9786041000002\nborrow 9786041000001\nreturn 9786041000001\nborrow 123\nhelp\nquit\nlist\n",
			want: []string{
				"GoLib v0.1",
				"hết sách: Số Đỏ",
				"đã mượn: Dế Mèn phiêu lưu ký",
				"phiếu #1: mượn 01/12/2026 09:30, hạn trả 15/12/2026",
				"đã trả: Dế Mèn phiêu lưu ký",
				"phiếu #1: trả 01/12/2026 09:30, trễ 0 ngày, phí 0 đ",
				"không tìm thấy: 123",
				`lệnh không hợp lệ: "help"`,
				"tạm biệt",
			},
		},
		{
			name: "list, bỏ dòng trống, hết input thì vẫn chào",
			in:   "\n   \nlist\n",
			want: []string{
				"GoLib v0.1",
				"1. Dế Mèn phiêu lưu ký [9786041000001] còn 2/2",
				"2. Số Đỏ [9786041000002] còn 0/1",
				"3. Vũ trụ [9786041000003] còn 3/3",
				"4. Việt sử ký [9786041000004] còn 1/1",
				"5. Go [9786041000005] còn 2/2",
				"tạm biệt",
			},
		},
		{
			name: "shelf chỉ in sách còn trên kệ, cập nhật sau borrow",
			in:   "shelf\nborrow 9786041000001\nborrow 9786041000001\nshelf\nquit\n",
			want: []string{
				"GoLib v0.1",
				"Dế Mèn phiêu lưu ký [9786041000001] còn 2/2",
				"Vũ trụ [9786041000003] còn 3/3",
				"Việt sử ký [9786041000004] còn 1/1",
				"Go [9786041000005] còn 2/2",
				"đã mượn: Dế Mèn phiêu lưu ký",
				"phiếu #1: mượn 01/12/2026 09:30, hạn trả 15/12/2026",
				"đã mượn: Dế Mèn phiêu lưu ký",
				"phiếu #2: mượn 01/12/2026 09:30, hạn trả 15/12/2026",
				"Vũ trụ [9786041000003] còn 3/3",
				"Việt sử ký [9786041000004] còn 1/1",
				"Go [9786041000005] còn 2/2",
				"tạm biệt",
			},
		},
		{
			name: "return không vượt Copies, thiếu ISBN",
			in:   "return 9786041000003\nborrow\nquit\n",
			want: []string{
				"GoLib v0.1",
				"không có bản nào đang mượn: Vũ trụ",
				"cách dùng: borrow <isbn|id> [--date YYYY-MM-DD]",
				"tạm biệt",
			},
		},
		{
			name: "titles chỉ in tên sách còn trên kệ, newest in sách xuất bản mới nhất",
			in:   "titles\nborrow 9786041000001\nborrow 9786041000001\ntitles\nnewest\nquit\n",
			want: []string{
				"GoLib v0.1",
				"Dế Mèn phiêu lưu ký",
				"Vũ trụ",
				"Việt sử ký",
				"Go",
				"đã mượn: Dế Mèn phiêu lưu ký",
				"phiếu #1: mượn 01/12/2026 09:30, hạn trả 15/12/2026",
				"đã mượn: Dế Mèn phiêu lưu ký",
				"phiếu #2: mượn 01/12/2026 09:30, hạn trả 15/12/2026",
				"Vũ trụ",
				"Việt sử ký",
				"Go",
				"mới nhất: Go (2015)",
				"tạm biệt",
			},
		},
		{
			name: "member tra Repo bạn đọc theo ID",
			in:   "member 1\nmember 9\nmember abc\nmember\nquit\n",
			want: []string{
				"GoLib v0.1",
				"bạn đọc #1: Nguyễn Văn An <an@example.com>",
				"không tìm thấy bạn đọc: 9",
				`id không hợp lệ: "abc"`,
				"cách dùng: member <id>",
				"tạm biệt",
			},
		},
		{
			name: "report thống kê theo thể loại, thứ tự Genre tăng dần",
			in:   "report\nquit\n",
			want: []string{
				"GoLib v0.1",
				"Fiction: 2",
				"Science: 1",
				"History: 1",
				"Tech: 1",
				"tạm biệt",
			},
		},
		{
			name: "bảng phí",
			in:   "fees\nquit\n",
			want: []string{
				"GoLib v0.1",
				"0 ngày: 0 đ",
				"5 ngày: 25000 đ",
				"10 ngày: 50000 đ",
				"15 ngày: 75000 đ",
				"20 ngày: 100000 đ",
				"25 ngày: 100000 đ",
				"tạm biệt",
			},
		},
		{
			name: "demo: method Book/Genre với pointer và value receiver",
			in:   "demo\nquit\n",
			want: []string{
				"GoLib v0.1",
				"true",
				"true",
				"false",
				"#1 Lập trình Go (2024) [Tech] 0/2",
				"Genre(9)",
				"tạm biệt",
			},
		},
		{
			name: "describe: type switch và embedding",
			in:   "describe\nquit\n",
			want: []string{
				"GoLib v0.1",
				"int 42",
				`string "Go"`,
				"Stringer Tech",
				"kiểu khác float64",
				"nil",
				"Stringer #2 Lập trình Go (2024) [Tech] 2/2 [ebook 12MB]",
				"Available sau Borrow: 1",
				"tạm biệt",
			},
		},
		{
			name: "tech: generic method Shelf.Map lấy tiêu đề và năm",
			in:   "tech\nquit\n",
			want: []string{
				"GoLib v0.1",
				"[Go Rust] [2015 2018]",
				"4 đầu sách, 3 còn trên kệ",
				"tạm biệt",
			},
		},
		{
			name: "lend: lỗi nghiệp vụ ánh xạ sang tiếng Việt, đủ MaxLoans thì từ chối",
			in:   "lend 99 1\nlend 2 1\nlend 1 1\nlend 3 1\nlend 3 1\nlend 3 1\nlend\nlend x 1\nquit\n",
			want: []string{
				"GoLib v0.1",
				"thao tác borrow sách book=99 (bạn đọc 1) thất bại: Không tìm thấy sách",
				"thao tác borrow sách book=2 (bạn đọc 1) thất bại: Sách đã hết bản",
				"Đã mượn sách book=1 cho bạn đọc 1",
				"Đã mượn sách book=3 cho bạn đọc 1",
				"Đã mượn sách book=3 cho bạn đọc 1",
				"thao tác borrow sách book=3 (bạn đọc 1) thất bại: Đã mượn tối đa 3 cuốn",
				"cách dùng: lend <bookID> <memberID>",
				"ID không hợp lệ: x 1",
				"tạm biệt",
			},
		},
		{
			name: "gen: for range trên channel đã đóng",
			in:   "gen\nquit\n",
			want: []string{"GoLib v0.1", "dòng 1", "dòng 2", "dòng 3", "tạm biệt"},
		},
		{
			name: "fetch: nguồn 50ms kịp, nguồn 300ms quá hạn 100ms, select default",
			in:   "fetch\nquit\n",
			want: []string{
				"GoLib v0.1",
				"dữ liệu từ kho-a",
				"fetch kho-b: context deadline exceeded",
				"errors.Is(err, context.DeadlineExceeded): true",
				"chưa có thông báo",
				"tạm biệt",
			},
		},
		{
			name: "pipeline: fan-out 3 stage parse, bỏ dòng hỏng",
			in:   "pipeline\nquit\n",
			want: []string{"GoLib v0.1", "C", "Go", "Rust", "tạm biệt"},
		},
		{
			name: "sources: Group trả lỗi kho-b, kho-c bị huỷ",
			in:   "sources\nquit\n",
			want: []string{"GoLib v0.1", "lỗi: kho-b: checksum mismatch", "đã nhập 2 sách", "tạm biệt"},
		},
		{
			name: "trap: nil có kiểu và errors.As với value/pointer",
			in:   "trap\nquit\n",
			want: []string{
				"GoLib v0.1",
				"validateBad(sách hợp lệ) == nil: false",
				"validateOK(sách hợp lệ) == nil: true",
				"errors.As(&CodeError{422}, CodeError): false",
				"errors.As(CodeError{422}, CodeError): true 422",
				"tạm biệt",
			},
		},
		{
			name: "validate: errors.Join gom ba lỗi, errors.AsType lấy trường đầu tiên",
			in:   "validate\nquit\n",
			want: []string{
				"GoLib v0.1",
				"ISBN: must have 13 digits",
				"Title: is empty",
				"Available: must be in [0, Copies]",
				"lỗi đầu tiên ở trường ISBN",
				"Validate() == nil: true",
				"tạm biệt",
			},
		},
		{
			name: "import: recover biến panic của dòng hỏng thành lỗi",
			in:   "import\nquit\n",
			want: []string{
				"GoLib v0.1",
				"nhập 2/3 dòng, 1 lỗi",
				`lỗi: parse "bad-line": runtime error: index out of range [1] with length 1`,
				"tạm biệt",
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var out strings.Builder
			if err := run(strings.NewReader(c.in), &out, sampleDir(t)); err != nil {
				t.Fatalf("run trả lỗi: %v", err)
			}
			if got, want := out.String(), strings.Join(c.want, "\n")+"\n"; got != want {
				t.Errorf("output sai\n got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// import với tên nguồn chạy đồng thời nên thứ tự các dòng "đang nhập" không xác định:
// kiểm tra theo tập hợp, và "xong" phải đứng ngay trước "tạm biệt".
func TestRunImportSources(t *testing.T) {
	var out strings.Builder
	in := "import kho-a.csv kho-b.csv kho-c.csv\nquit\n"
	start := time.Now()
	if err := run(strings.NewReader(in), &out, sampleDir(t)); err != nil {
		t.Fatal(err)
	}
	elapsed := time.Since(start)

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 6 || lines[0] != "GoLib v0.1" || lines[4] != "xong" || lines[5] != "tạm biệt" {
		t.Fatalf("output = %q", lines)
	}
	got := lines[1:4]
	slices.Sort(got)
	want := []string{"đang nhập kho-a.csv", "đang nhập kho-b.csv", "đang nhập kho-c.csv"}
	if !slices.Equal(got, want) {
		t.Errorf("các dòng đang nhập = %q, muốn %q", got, want)
	}
	if elapsed >= 3*readDelay {
		t.Errorf("mất %v, muốn đồng thời (< %v)", elapsed, 3*readDelay)
	}
}

func TestRunImportTime(t *testing.T) {
	var out strings.Builder
	if err := run(strings.NewReader("importtime kho-a.csv kho-b.csv kho-c.csv\nimporttime\nquit\n"), &out, sampleDir(t)); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"tuần tự: 3", "đồng thời: 1", "cách dùng: importtime"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output thiếu %q:\n%s", want, out.String())
		}
	}
}
