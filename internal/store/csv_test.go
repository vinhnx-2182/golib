package store

import (
	"bytes"
	"strings"
	"testing"
)

const header = "id,isbn,title,author,year,genre,copies,available\n"

func TestCSV(t *testing.T) {
	const ok = "1,9786041000001,Dế Mèn phiêu lưu ký,Tô Hoài,1941,Fiction,2,2\n"
	cases := []struct {
		name    string
		in      string
		books   int
		wantErr string // rỗng nghĩa là đọc được và ghi lại ra đúng chuỗi in
	}{
		{name: "rỗng chỉ có tiêu đề", in: header},
		{name: "tên sách chứa dấu phẩy và dấu nháy", books: 2,
			in: header + ok + "2,9786041000002,\"Tôi, \"\"Robot\"\"\",Asimov,1950,Science,1,0\n"},
		{name: "thiếu cột", in: header + ok + "2,9786041000002,Số Đỏ,1936,Fiction,1,0\n",
			wantErr: "wrong number of fields"},
		{name: "năm không phải số ở dòng 4",
			in:      header + ok + ok + "3,9786041000003,Vũ trụ,Hawking,abc,Science,3,3\n",
			wantErr: "dòng 4"},
		{name: "thể loại lạ", in: header + "1,9786041000001,A,B,2000,Poetry,1,1\n",
			wantErr: `dòng 2: thể loại lạ: "Poetry"`},
		{name: "available vượt copies", in: header + "1,9786041000001,A,B,2000,Tech,1,2\n",
			wantErr: "dòng 2: Available"},
		{name: "sai tiêu đề", in: "a,b,c,d,e,f,g,h\n", wantErr: "dòng 1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			books, err := ReadBooks(strings.NewReader(c.in))
			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Fatalf("lỗi = %v, muốn chứa %q", err, c.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(books) != c.books {
				t.Fatalf("đọc %d sách, muốn %d", len(books), c.books)
			}
			var out bytes.Buffer
			if err := WriteBooks(&out, books); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); got != c.in {
				t.Errorf("round-trip sai\n got: %q\nwant: %q", got, c.in)
			}
		})
	}
}
