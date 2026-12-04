<p align="center"><img src="assets/brand/bilakey-logo.svg" alt="BilaKey" width="100"></p>

# BilaKey PC 2.6.0

Bộ gõ Unicode tiếng Việt cho Windows, với trợ lý DeepSeek và tiện ích văn phòng mở từ biểu tượng **B** cạnh đồng hồ. Bộ gõ và mô hình khôi phục dấu chạy trực tiếp trên máy.

## Cài trên Windows

Trong lần chạy CI của phiên bản 2.6.0, tải gói **BilaKey-PC-Windows**, giải nén rồi chạy **BilaKey-PC-2.6.0-Setup.exe**. Bộ cài chọn x64, x86 hoặc ARM64 theo máy, tạo lối tắt ở Start và đăng ký gỡ cài đặt cho người dùng hiện tại. Có thể chạy trực tiếp tệp portable tương ứng. Chọn **Mở rộng → Khởi động cùng Windows** để chạy sau khi đăng nhập. Dấu **×** ở cửa sổ chính thu bộ gõ về khay hệ thống. [Các bản build Windows](https://github.com/xulytiengviet/BilaKey_PC/actions/workflows/ci.yml) · [Bản phát hành trước 2.5.5](https://github.com/xulytiengviet/BilaKey_PC/releases/tag/2.5.5)

## Gõ và chuyển đổi

| Phím tắt | Chức năng | Ví dụ |
|---|---|---|
| Ctrl+Shift+1 | Giải mã CVNSS4.0 bằng lõi 5.1 | `tizb vidf` → `tiếng việt` |
| Ctrl+Shift+2 | Gõ Telex, VNI hoặc kết hợp phím chữ và số | `tieengs` và `tieng61` → `tiếng` |
| Ctrl+Shift+3 | Nhận cả ba kiểu gõ trong cùng câu | `tieengs viet65 qyl` → `tiếng việt quỳ` |
| Ctrl+Shift+4 | Gõ chữ không dấu và phục hồi khi kết thúc mỗi từ | Dự đoán từ đang gõ dựa vào từ vừa xác nhận |
| Ctrl+Shift+0 | Đổi cách đọc của từ hiện tại ở chế độ tự động hoặc CVNSS4.0 | `ses` có thể là `sé` hoặc `sẽ` |
| Ctrl+Shift+5 | Mở Trợ lý & văn phòng | Khôi phục dấu cả đoạn, đổi kiểu gõ, chat, dịch, soát lỗi |
| Ctrl+Shift+Space | Bật hoặc tắt bộ gõ | Nhập nguyên văn khi cần |

Ở chế độ tự động, BilaKey ưu tiên kết quả VNI/Telex hợp chính tả khi nhiều quy ước cùng khớp. Chế độ **Không dấu** giữ phím gốc để sửa bằng Backspace và giữ cách viết ban đầu khi hai dự đoán sát điểm nhau. Trong **Trợ lý → Khôi phục dấu cả đoạn**, mô hình xét cả từ phía sau. Ví dụ, `Toi mua doi dep moi.` cho kết quả `Tôi mua đôi dép mới.` Ô trạng thái liệt kê các từ nên xem lại. Tên riêng và từ đồng âm vẫn cần người viết quyết định.

Trong Trợ lý, có thể dán văn bản và chọn chiều **VNI/Telex/CVNSS4.0 → Unicode NFC** hoặc **Unicode → Telex, VNI, CVNSS4.0**. Telex và VNI ở chiều xuất là chuỗi phím có thể gõ lại. Các mã CVNSS4.0 nhập nhằng dùng chính sách chọn ứng viên của lõi. [Quy tắc CVNSS4.0](docs/CVNSS_CORE_SPEC.md)

## Chat và văn phòng

1. Từ khay hệ thống chọn **Cấu hình DeepSeek và Harness**, dán khóa API cá nhân, chọn mô hình rồi nhấn **Lưu cấu hình**. Mặc định là `deepseek-flash`. Windows DPAPI bảo vệ khóa theo tài khoản hiện tại. [Tài liệu API DeepSeek](https://api-docs.deepseek.com/)
2. Mở **Trợ lý** và chọn **Chat**, **Dịch** hoặc **Soát chính tả**. **Gửi DeepSeek** gửi nội dung qua HTTPS. Chat giữ tối đa 10 cặp hỏi–đáp gần nhất trong RAM. Dịch và soát lỗi chỉ gửi đoạn đang xử lý. Có thể dừng câu trả lời đang phát hoặc bắt đầu một cuộc chat mới. [Giao diện tham khảo của DeepSeek](https://github.com/deepseek-ai/chat-demo)
3. Chọn **Email và lịch** từ Trợ lý để đưa kết quả vào một bản soạn mới, hoặc mở từ khay hệ thống để soạn từ đầu. **Mở thư để gửi** chuyển người nhận, tiêu đề và nội dung sang ứng dụng email mặc định. Người dùng duyệt thư và nhấn Gửi trong ứng dụng đó.
4. Để tạo lịch, nhập tiêu đề, thời gian bắt đầu và kết thúc theo giờ địa phương, rồi chọn **Lưu lịch .ics**. **Số tuần = 1** tạo một sự kiện. **Số tuần = 15** tạo 15 buổi học cùng thứ và giờ, kể cả buổi đầu. Mở tệp để nhập vào Outlook hoặc ứng dụng lịch. Tạo một chuỗi cho mỗi khung giờ khác nhau của thời khóa biểu.

## Harness Open Source

Mục **Cấu hình → Chạy Harness cục bộ** khởi động nền tảng `harness/harness` thật qua Docker Desktop ở chế độ Linux containers. Lần đầu Docker tải image, tạo container `bilakey-harness` và volume `bilakey-harness-data`. Giao diện web mở ở `http://127.0.0.1:3000` khi dịch vụ sẵn sàng. Có thể đánh dấu **Khởi động Harness cục bộ cùng BilaKey**. Máy đã có máy chủ Harness dùng trường **Địa chỉ máy chủ Harness → Mở địa chỉ**. Đăng nhập và cấu hình kho, pipeline hoặc runner trong Harness. Dừng dịch vụ bằng `docker stop bilakey-harness` khi hết phiên làm việc. [Mã nguồn và cách vận hành Harness](https://github.com/harness/harness)

## Dành cho nhà phát triển

```sh
go test ./...
go run ./cmd/bilakey-cli -method auto -text "tieengs viet65 qyl"
go run ./cmd/bilakey-cli -method unicode -to cvnss -text "Tiếng Việt"
go run ./cmd/bilakey-cli -method plain -text "Toi mua doi dep moi."
```

Lõi Win32, khôi phục dấu và soạn lịch dùng dữ liệu cục bộ. Trợ lý gọi DeepSeek theo thao tác gửi. Bộ cài và các tệp portable có SHA-256. [Build và kiểm thử](BUILD.md) · [Quyền riêng tư](SECURITY.md) · [Giấy phép thành phần](THIRD_PARTY_NOTICES.md)

Long Ngo phát triển BilaKey PC. Ghi nhận NNC Trần Tư Bình và cộng đồng CVNSS4.0. [Giấy phép MIT của BilaKey PC](LICENSE) [Cộng đồng CVNSS4.0 và Bộ gõ BilaKey](https://www.facebook.com/groups/251479779599477)
