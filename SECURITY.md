# 🔐 Chính sách an toàn

## Báo cáo lỗ hổng

Không đăng công khai dữ liệu nhạy cảm, PoC khai thác hoặc thông tin cá nhân. Hãy mở một GitHub Security Advisory riêng tư khi chức năng đó khả dụng, hoặc liên hệ maintainer qua hồ sơ GitHub của dự án.

Thông tin nên có:

- phiên bản và SHA-256;
- Windows/kiến trúc;
- ứng dụng đích;
- bước tái hiện tối thiểu;
- tác động;
- log không chứa nội dung mật khẩu hoặc clipboard riêng tư.

## Mô hình đe dọa

BilaKey là phần mềm nhập liệu toàn cục, vì vậy các vùng nhạy cảm gồm keyboard hook, Unicode injection, clipboard fallback, macro và cấu hình khởi động.

Cam kết 2.0:

- không telemetry;
- không tải rule lúc chạy;
- clipboard fallback mặc định tắt;
- macro mặc định tắt;
- tạm dừng trên Win32 `ES_PASSWORD` mặc định bật;
- cấu hình ghi với quyền người dùng và cơ chế atomic;
- build phát hành phải có checksum, SBOM và Authenticode trước nhãn stable.

## Giới hạn đã biết

Control mật khẩu tùy biến của Chromium/Electron không phải lúc nào cũng mang `ES_PASSWORD`. Vì thế bản chưa qua password matrix không được xem là hoàn tất Gate D.

## Dữ liệu của trợ lý 2.6

Keyboard hook xử lý phím và ngữ cảnh cục bộ. Khi người dùng bấm **Gửi DeepSeek**, cửa sổ trợ lý gửi nội dung tới `https://api.deepseek.com/chat/completions`. Lịch sử chat trong RAM được xóa khi đóng Trợ lý hoặc bắt đầu cuộc chat mới. Dịch và soát lỗi gửi riêng từng yêu cầu. Ô nhập khóa DeepSeek luôn được loại khỏi bộ gõ. Khóa cấu hình dùng Windows DPAPI theo tài khoản người dùng và có thể xóa trong ứng dụng.

Email mở qua trình xử lý `mailto:` của Windows. Dữ liệu lịch được ghi tại đường dẫn người dùng chọn. Dịch vụ Harness cục bộ có cổng web trên loopback và volume riêng. Tùy chọn chạy Harness cùng BilaKey mặc định tắt.
