# Tài liệu sản phẩm tạo kênh: luồng tương tác và logic sản phẩm

> Loại tài liệu: mô tả sản phẩm (dành cho đội sản phẩm, kỹ thuật, kiểm thử và vận hành)
> Nguồn sự thật: mã nguồn thực tế trong working tree `main` hiện tại của Uter (kiểm kê 2026-12-06), không phải thiết kế đề xuất
> Tài liệu liên quan: xem `CREATE-CHANNEL-SOP.md` trong cùng thư mục cho các bước vận hành; bài này giải thích "tại sao thiết kế như vậy và hệ thống vận hành ra sao"
> Ngôn ngữ: bản gốc là tiếng Trung giản thể; các bản dịch en / zh-TW / fr / ru / ja / vi nằm trong các tệp cùng tên có hậu tố `-<lang>` trong cùng thư mục

---

## 1. Vị trí sản phẩm và mục tiêu cốt lõi

Tạo kênh là một trình hướng dẫn hoàn chỉnh kết nối một nhà cung cấp AI bên ngoài (upstream) vào gateway Uter, để các mô hình của nhà cung cấp có thể được định giá, định tuyến và tính cước. Nó giải quyết đồng thời bốn nhóm vấn đề:

1. **Kết nối**: điền địa chỉ và thông tin xác thực upstream an toàn, hỗ trợ khóa do cài đặt hệ thống quản lý, tránh để khóa lọt vào trình duyệt hoặc nhật ký.
2. **Chọn mô hình**: lấy mô hình từ danh mục upstream, do con người chọn rõ phạm vi phục vụ (lựa chọn thủ công là ranh giới tuyệt đối).
3. **Định giá**: lấy giá chính thức và giá kênh (chỉ để đối chiếu, không ghi), cấu hình quy tắc giá bán và chu kỳ cập nhật tự động.
4. **Xuất bản**: chỉ kích hoạt kênh từ bản nháp sang trạng thái có hiệu lực khi "mọi mô hình đã chọn đều có đúng một dòng giá có thể tính cước".

Tóm lại: **luồng tạo là một trình hướng dẫn mang tính giao dịch: trước tích lũy bản nháp, rồi bổ sung từng bước, cuối cùng mới đi qua một cổng kiểm soát thống nhất để xuất bản; nếu bất kỳ bước nào không thỏa điều kiện tính cước, kênh vẫn dừng ở bản nháp, tuyệt đối không lên production với giá chưa đầy đủ.**

---

## 2. Vai trò, điểm vào và ranh giới

- **Điểm vào**: nút "Tạo kênh" trong danh sách kênh → trang chọn nhà cung cấp → drawer cấu hình sáu bước.
- **Quyền**: tạo cần `ChannelSensitiveWrite` (quyền ghi nhạy cảm); các endpoint chỉ đọc như xem trước giá chỉ cần `ChannelRead`.
- **Chỉnh sửa dùng lại cùng trình hướng dẫn**: tạo và chỉnh sửa đi qua đúng sáu bước giống nhau, chỉ khác nhãn hành động ở cuối ("Tạo kênh" / "Cập nhật kênh"). Điều này đảm bảo mọi loại kênh đều được dẫn qua cùng một nhánh giao diện trên cả hai luồng (`providerTargetFromChannelType` khôi phục thống nhất loại nhà cung cấp).
- **Phân loại nhà cung cấp (`ChannelProviderTarget`)**:
  - `builtin`: các loại kênh tích hợp sẵn (OpenAI / Claude / Alibaba Bailian / Ollama / custom nâng cao...);
  - `plugin`: kênh plugin tác vụ;
  - `uterapi`: Uter.api (nhiều khe thông tin xác thực, tạo hàng loạt theo nhóm tính cước);
  - `uterroute`: Uter Route (dựa trên danh mục, đối soát toàn bộ mô hình).
- **Ranh giới khóa**: trình duyệt luôn chỉ giữ khóa đã che hoặc chỗ trống; khóa thật do máy chủ giữ trong cài đặt hệ thống và được máy chủ điền lại khi tạo bản nháp.

---

## 3. Mô hình tương tác sáu bước

Trình hướng dẫn chia cấu hình thành sáu section (`channel-configuration.tsx`). Ý định thiết kế: "mỗi bước chỉ tập trung vào một nhóm quyết định, trạng thái có thể kiểm tra và xác định vị trí độc lập".

| Bước | Tên | Tương tác người dùng | Logic sản phẩm của hệ thống |
|---|---|---|---|
| 1 | Kết nối kênh | Chọn nhà cung cấp, điền tên/khóa/nhóm, tự động điền địa chỉ API | Kiểm tra trường kết nối; điền lại thông tin xác thực từ cài đặt hệ thống; xác định chế độ đa khóa |
| 2 | Lấy mô hình | Nhấn "Lấy từ upstream", chọn mô hình cần phục vụ | Mỗi loại kênh dùng nguồn danh mục khác nhau; lựa chọn thủ công tạo ranh giới tuyệt đối |
| 3 | Lấy giá | Xem bảng đối chiếu giá chính thức / giá kênh (chỉ đọc) | Lấy giá upstream theo thời gian thực + bổ sung theo chuỗi ưu tiên giá chính thức; hiển thị lý do không khả dụng, không ghi vào cơ sở dữ liệu |
| 4 | Cấu hình giá | Chọn cơ sở giá, loại giá cơ sở, quy tắc định giá, nhập giá trị và nhấn "Áp dụng" | Lưu tạm ảnh chụp quy tắc định giá hàng loạt; chỉ áp dụng rõ ràng mới có hiệu lực, tránh "đã nhập nhưng chưa lưu" |
| 5 | Cập nhật tự động | Đặt chiến lược số lượng mô hình, hai khoảng làm mới, nhấn "Lưu tạm nhịp cập nhật"; giữ trạng thái bật | Lưu tạm ảnh chụp lịch biểu; chỉ ghi khi gửi rõ ràng, chuyển tab không làm mất |
| 6 | Cài đặt khác | Định tuyến, xử lý yêu cầu, truyền trường, ghi chú nội bộ... | Gom mọi cấu hình nâng cao vào section `other`, tự phân loại theo ánh xạ trường → section |
| Cuối | Gửi | Nhấn "Tạo kênh" | Bản nháp → bổ sung cấu hình → ghi quy tắc → xuất bản nguyên tử, xem mục 6 |

**Trạng thái bước**: mỗi section có bốn trạng thái `idle / configured / ready / error`, do `getChannelConfigurationState` suy ra từ giá trị biểu mẫu và lỗi kiểm tra. Bước kết nối chỉ chuyển sang `ready` khi "tên không rỗng, loại hợp lệ, có khóa (hoặc khóa được quản lý) và không có lỗi trường kết nối". Lỗi sẽ làm sáng cả section và block tương ứng, dùng để chuyển tiêu điểm — đó là cách hiện thực hóa nguyên tắc "xác định lỗi đến đúng bước".

---

## 4. Logic sản phẩm chi tiết theo từng bước

### 4.1 Bước 1: Kết nối kênh

- **Chọn nhà cung cấp**: văn bản tùy chọn kèm số loại (ví dụ `loại #64 / #65 / #17`), vì cùng một tên hiển thị có thể ứng với nhiều loại kênh; số loại giúp loại bỏ mơ hồ.
- **Điền lại thông tin xác thực được quản lý**: khi khóa hoặc địa chỉ API để trống, máy chủ (`applyChannelProviderCredentialsDetailed`) đọc thông tin xác thực đã lưu của nhà cung cấp từ cài đặt hệ thống và điền lại, cùng với Add Mode và chế độ đa khóa — nếu không, bản nháp sẽ được tạo nhầm thành một khóa, cuối cùng gửi nhiều dòng khóa trong một header Authorization và bị từ chối.
- **Chế độ đa khóa**: `IsMultiKey` được xác định ngay khi tạo bản nháp, tránh sai lệch hành vi do "tạo rồi mới sửa".
- **Khóa idempotent**: trình hướng dẫn tạo một khóa ổn định trong toàn bộ vòng đời; gửi lại dùng cùng một lô kênh, tuyệt đối không tạo trùng.

### 4.2 Bước 2: Lấy mô hình

- **Nguồn danh mục theo loại kênh**:
  - Uter.api: `/v1/models` liệt kê toàn bộ mô hình mà khóa nhìn thấy, nhưng **chỉ mô hình có `enable_groups` khớp nhóm tính cước đã chọn mới có giá kênh**;
  - Uter Route: danh mục giá `/api/pricing` là nguồn có thẩm quyền, cấm dùng `/v1/models` trần;
  - Alibaba Bailian: phân biệt mô hình upstream thông thường và tiện ích mở rộng plugin, cả hai đều cần chọn.
- **Lựa chọn thủ công là ranh giới tuyệt đối**: danh sách mô hình đã chọn là nguồn sự thật duy nhất về "kênh này phục vụ cái gì". Đồng bộ tự động / theo lịch / theo danh mục chỉ được cập nhật thuộc tính của mô hình đã chọn, không được thêm hay xóa. Ngoại lệ chỉ gồm: cấp giá trị ban đầu khi kênh chưa có mô hình, người dùng tự thêm/xóa, và opt-in rõ ràng "đồng bộ với upstream".
- **Ràng buộc sản phẩm**: không chọn tất cả rồi gửi ngay — bước 3 sẽ cho biết "số mô hình có giá M", phải hội tụ về "đã chọn N == có giá M".

### 4.3 Bước 3: Lấy giá (chỉ đọc)

- **Đối chiếu hai nguồn**: giá chính thức đến từ chuỗi ưu tiên giá chính thức toàn cục (trang web nhà sản xuất → Models.dev → LiteLLM → ứng viên suy ra từ upstream), giá kênh đến từ báo giá tài khoản upstream. Hai bên bị cô lập danh tính nghiêm ngặt, không tự điền lại cho nhau.
- **Hiển thị lý do khi giá chính thức không khả dụng**: tham chiếu hết hạn / chờ xác minh / không có nguồn tham chiếu / chỉ có biểu thức upstream... đồng thời hiển thị biểu thức tính cước ở cột riêng. Đây là quyết định sản phẩm "không nâng biểu thức thành giá chính thức" — biểu thức là hợp đồng tính cước, không phải bảng giá của nhà sản xuất.
- **Endpoint tạo**: `/api/channel/price-preview` nhận các trường kết nối của biểu mẫu, dùng lại fetcher chỉ đọc của từng kênh, không ghi kênh, dòng giá hay phiên bản nào.
- **Endpoint chỉnh sửa**: `/api/channel/:id/price-preview` máy chủ dựa vào channelId lấy khóa đã lưu để lấy giá thời gian thực; trình duyệt chỉ nhận khóa đã che và không gửi lại thông tin xác thực; cũng không ghi cơ sở dữ liệu. Điều này khắc phục giới hạn trước đây là chế độ chỉnh sửa chỉ thấy ảnh chụp lịch sử, không làm mới được giá chính thức.
- **Uter.api**: có thêm bản xem trước danh mục riêng, hiển thị theo nhóm tính cước hiện tại, giúp mô hình mới chọn trong chế độ chỉnh sửa có giá nhìn thấy ngay.

### 4.4 Bước 4: Cấu hình giá

- **Ba quyết định**: cơ sở giá (giá chính thức / giá kênh), loại giá cơ sở (giá chính thức / báo giá upstream), quy tắc định giá (bội số cố định / discount-plus...) + giá trị.
- **"Áp dụng" rõ ràng**: nhập giá trị chỉ là nháp; phải nhấn "Áp dụng" thì ảnh chụp quy tắc `pricingSnapshot` mới được đưa vào đường ống gửi. Sản phẩm phòng trường hợp "đã nhập nhưng chưa lưu, tạo ra kênh với giá mặc định".
- **Tính hợp lệ của quy tắc do backend phán quyết**: xung đột chiều, phạm vi bội số, giới hạn `discount_plus` và xung đột bậc thật đều được Go xử lý; frontend chỉ áp đặt ràng buộc tương tác.
- **Discount-plus loại trừ lẫn nhau**: được tính trên hai cơ sở là giá kênh và giá chính thức, đồng thời loại trừ với cơ sở "giá hiện tại".

### 4.5 Bước 5: Cập nhật tự động

- **Chiến lược số lượng mô hình**: giữ đồng bộ với kênh upstream / giữ đồng bộ với lựa chọn thủ công. Chỉ cái trước là opt-in rõ ràng mới cho phép tự động thêm/xóa mô hình; cái sau (mặc định) giữ ranh giới thủ công.
- **Hai khoảng độc lập**: khoảng làm mới giá chính thức và khoảng làm mới giá kênh.
- **"Lưu tạm nhịp cập nhật" rõ ràng**: giống "Áp dụng" ở bước 4, là một hành động lưu riêng; chuyển tab không làm mất nhưng nếu không lưu tạm thì sẽ không ghi.
- **Nguồn quy tắc duy nhất**: định giá tự động chỉ đọc `batch_pricing_config` của kênh; basis/mode/value ẩn trong lịch biểu không tham gia; không có quy tắc hợp lệ hoặc danh sách mô hình rỗng đều fail-closed.

---

## 5. Khác biệt theo loại kênh (góc nhìn sản phẩm)

| Khía cạnh | Uter.api (64) | Uter Route (65) | Alibaba Bailian | Kênh tích hợp thông thường |
|---|---|---|---|---|
| Cách tạo | Tạo hàng loạt theo nhiều khe xác thực (mỗi nhóm một dòng) | Một kênh | Một kênh | Một kênh |
| Trường nhóm | Có, bắt buộc | Không | Không | Không |
| Danh mục mô hình | `/v1/models` + lọc theo ủy quyền nhóm | Danh mục giá `/api/pricing` (có thẩm quyền) | Danh mục upstream + chọn tất cả tiện ích plugin | Danh mục upstream |
| Chiến lược số lượng | Theo upstream | Theo upstream (đối soát toàn bộ) | Theo lựa chọn thủ công | Tùy cấu hình |
| Cơ sở giá | Giá chính thức | Giá kênh | Giá kênh | Tùy cấu hình |
| Loại giá cơ sở | Giá chính thức | Báo giá upstream | Báo giá upstream | Tùy cấu hình |
| Quy đổi đặc biệt | Quy ước lịch sử `1 RMB = 1 USD` (chỉ kênh này, có phiên bản) | Không | Nhân dân tệ quy đổi sang đô la theo tỷ giá hệ thống | Không |
| Cổng xuất bản | Chặn mô hình không được ủy quyền theo nhóm | Cấm xuất bản khi không chọn; đối soát toàn bộ mô hình đang bán | Cần thu gọn các dòng review-only | Kiểm tra khả năng tính cước chung |

---

## 6. Máy trạng thái gửi và xuất bản

### 6.1 Đường ống gửi (trạng thái tạo)

```
Chọn nhà cung cấp → điền thông tin kết nối
  → [gửi] tạo/dùng lại bản nháp (POST /channel/draft, idempotent)
  → đồng bộ giá upstream (provisionCreatedChannel)
  → ghi cấu hình định giá hàng loạt (saveChannelBatchPricingConfig)
  → áp dụng giá đã lưu tạm (batchChannelModelPricing, dry_run=false)
  → ghi lịch cập nhật tự động (setChannelPricingSchedule)
  → lưu thông tin xác thực console (nếu có)
  → lưu cuối + xuất bản (channelMutation → UpdateChannel / publish)
```

**Quyết định sản phẩm then chốt**:

- Bản nháp chỉ được tạo khi gửi cuối, không tạo trong lúc người dùng điền biểu mẫu — nếu đồng bộ thất bại thì bản nháp vẫn ở lại để thử lại.
- Khóa idempotent xuyên suốt bản nháp và lần lưu cuối: thử lại dùng lại kết quả lần đầu, không tạo trùng kênh.
- Quy tắc giá, lịch biểu và thông tin xác thực console là ba hành động gửi độc lập; bất kỳ bước nào lỗi cũng giữ bản nháp, không xuất bản kênh dang dở.

### 6.2 Nhánh tạo hàng loạt Uter.api

Uter.api không đi đường một bản nháp: `createUterAPIChannels` tạo kênh theo từng khe thông tin xác thực. Mỗi khe (nhóm + khóa + thương hiệu tùy chọn) sinh một kênh; khe trống hoặc thiếu khóa sẽ bị chặn trước khi gửi và quay lại bước 1. Thương hiệu chỉ được gửi khi người vận hành chỉnh sửa rõ ràng, nếu không mỗi nhóm giữ logo tích hợp sẵn.

### 6.3 Cổng xuất bản

`POST /channel/draft/:id/publish` phán quyết theo thứ tự:

1. **Idempotent**: xuất bản lặp lại trả cùng kết quả, không lặp tác dụng phụ;
2. **Khóa đồng thời**: các lần xuất bản cùng kênh đồng thời trả 409, không ghi đè nhau;
3. **Đã xuất bản**: trả thành công idempotent và dựng lại abilities;
4. **Dấu bản nháp**: kênh không phải bản nháp bị từ chối (`Only draft channels can be published`);
5. **Lựa chọn rỗng**: Uter Route không chọn mô hình thì từ chối trực tiếp;
6. **Cổng giá có thể tính cước**: với mỗi mô hình đã chọn yêu cầu đúng một dòng giá ở trạng thái `configured`, có biểu thức giá bán và số phiên bản hợp lệ; nếu không trả `CHANNEL_DRAFT_PRICING_NOT_BILLABLE` kèm tên mô hình và lý do (`PRICE_MISSING / SALE_PRICE_MISSING / PRICE_IDENTITY_AMBIGUOUS / PRICE_EXPRESSION_INVALID`).
7. **Xuất bản thành công**: `status=1`, xóa dấu bản nháp, `pricing_mode=CHANNEL_SCOPED_ACTIVE`, abilities được dựng lại một-một theo mô hình đã chọn.

**HTTP 200 không có nghĩa là xuất bản thành công**: lỗi cổng được trả ở tầng nghiệp vụ dưới dạng `success=false`; phải đọc thân phản hồi để phán đoán.

### 6.4 Phục hồi sau sự cố

- Lỗi đồng bộ: bản nháp được giữ lại, thử lại dùng cùng khóa idempotent;
- `PRICE_MISSING`: theo tên mô hình được trả, bỏ mô hình chưa được ủy quyền khỏi danh sách đã chọn, áp dụng lại quy tắc rồi xuất bản; cấm tự tạo dòng giá;
- Uter.api nếu lỗi kiểm tra lúc tạo sẽ dừng ở `status=0 / CHANNEL_SCOPED_PENDING` và **không có dấu bản nháp** — lúc này không gọi publish, phải đi qua apply định giá hàng loạt để sửa; khi thành công sẽ tự kích hoạt kênh (`activated=true`);
- Lỗi dựng lại cache sau xuất bản: phục hồi bằng thử lại idempotent, tuyệt đối không lùi phiên bản cơ sở dữ liệu.

---

## 7. Hợp đồng dữ liệu và cô lập danh tính

- **Giá chính thức / giá kênh / giá bán bị cô lập danh tính**: giá chính thức đến từ chuỗi tham chiếu chính thức độc lập, giá kênh là báo giá tài khoản upstream, giá bán là kết quả tính toán quy tắc; ba khái niệm không dùng chung một trường `price` mang nghĩa mơ hồ và không tự điền lại cho nhau.
- **Biểu thức tính cước không phải giá chính thức**: `billing_expr` là hợp đồng tính cước, official Tiers là bảng giá nhà sản xuất; hệ số của biểu thức không được ghi vào official Tiers.
- **Tính duy nhất của dòng giá**: mỗi mô hình đã chọn phải có đúng một dòng giá `configured`; dòng giá lịch sử được giữ lại, chỉ lọc theo lựa chọn mô hình hiện tại, không xóa vì "đồng bộ".
- **Danh mục kiểm tra**: sau xuất bản phải đồng thời thỏa `status=1`, dấu bản nháp đã xóa, `pricing_mode=CHANNEL_SCOPED_ACTIVE` và trong kiểm toán tính cước mọi mô hình đã chọn đều billable.

---

## 8. Ranh giới và điều cấm của sản phẩm

1. Không hiển thị lại hay ghi khóa thật vào trình duyệt; che chỉ để hiển thị.
2. Không tự động thay icon, tên, mô tả, tham số thanh toán do người vận hành nhập tay.
3. Không dùng trạng thái bản nháp để ghi đè kênh đang chạy: xem trước giá trong chế độ chỉnh sửa bắt buộc chỉ đọc.
4. Không tạo dòng giá giả, không nới lỏng kiểm tra, không đổi sự thật nghiệp vụ chỉ để vượt cổng xuất bản.
5. `status=3` (tự động tắt) là trạng thái vận hành, script không được tự khôi phục.
6. Sau khi tạo, lọc theo tên và xác nhận không có kênh trùng tên.

---

## 9. Quan hệ với các luồng khác

- **Chỉnh sửa**: cùng trình hướng dẫn sáu bước, xem trước giá chỉ đọc đi qua endpoint của máy chủ theo channelId; không đồng bộ giá trước khi người dùng nhấn "Cập nhật".
- **Cập nhật tự động**: `batch_pricing_config` và lịch biểu được lưu tạm lúc tạo là nguồn quy tắc duy nhất cho các lần làm mới tự động sau này.
- **Giám sát**: chỉ kiểm tra mô hình đã xuất bản, đang bán và có giá hợp lệ; không tham gia tạo/chỉnh sửa.
- **Trang giá**: chỉ tiêu thụ phiên bản giá và kết quả quy tắc do backend xuất bản, không tự tính lại tại frontend.
