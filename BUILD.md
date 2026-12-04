# Build BilaKey PC 2.6.0

Dùng Go 1.23 trở lên để chạy bộ kiểm thử và cross-build. Bộ cài chung cho Windows còn cần NSIS 3.08 trở lên trên Linux, với bộ ngôn ngữ tiếng Việt.

```sh
go test ./...
go vet ./...
scripts/package_windows.sh
(cd dist && sha256sum -c SHA256SUMS-2.6.0.txt)
```

Thư mục `dist` chứa **BilaKey-PC-2.6.0-Setup.exe**, ba bản portable x64, x86 và ARM64 cùng danh sách SHA-256. Đường dẫn cài mặc định là `%LOCALAPPDATA%\Programs\BilaKeyPC`. Cấu hình nằm trong `%APPDATA%\BilaKeyPC`. Khi cập nhật, thoát BilaKey qua khay hệ thống trước khi chạy bộ cài. Gỡ cài đặt giữ cấu hình người dùng và dữ liệu Harness. Có thể xóa khóa đã lưu trong cửa sổ Cấu hình dịch vụ.

## Kiểm thử

`scripts/build_release.sh` chạy thêm oracle JavaScript, tái sinh bảng tra Go, kiểm toán bằng Python/C++, kiểm thử race, benchmark và tạo bộ cài. Cần Node.js, Python 3 và g++. [Quy trình CI](.github/workflows/ci.yml)

```sh
go test -race ./...
GOOS=windows GOARCH=amd64 go vet -unsafeptr=false ./...
go test ./internal/core -run '^$' -fuzz FuzzDecodeCVNSSDoesNotPanic -fuzztime 5s
```

Job Windows chạy kiểm thử cửa sổ Win32, DPAPI, cài và gỡ im lặng, đối chiếu SHA-256 tệp đã cài với bản x64. Job cũng mở ứng dụng đã cài, kiểm tra xử lý khi cập nhật trong lúc đang gõ, rồi thoát bằng lệnh của cửa sổ chính. Kiểm thử DeepSeek dùng máy chủ HTTP mô phỏng cho luồng trả lời, lỗi và hủy. Job Harness khởi động image Docker thật trên Linux, kiểm tra HTTP, dừng rồi khởi động lại cùng container. Bộ unit test chạy được cả khi máy lập trình chưa có Docker. Để nghiệm thu trên máy sử dụng, gõ thử trong Word hoặc trình duyệt, gửi một lượt bằng khóa cá nhân, mở thư nháp bằng ứng dụng email và nhập một lịch học vào lịch của người dùng. Kiểm thử toàn cục cần thực hiện trên từng ứng dụng đích.

## Dữ liệu

Mô hình khôi phục dấu tích hợp có SHA-256 `c00688e86f93c9db54db55e209c51f5318543f0692d4e46b73ec9a0e5898eecc`. Bài test kiểm tra đúng nội dung mô hình và các câu đổi nghĩa theo ngữ cảnh. [Nguồn và giấy phép](THIRD_PARTY_NOTICES.md)
