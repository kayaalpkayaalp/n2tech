# NSOSYAL - Notification Microservice

Bu proje, bir sosyal medya platformu için tasarlanmış, gRPC ve Couchbase kullanan, Go ile yazılmış bir bildirim (notification) mikroservisidir. Clean Architecture ve Domain-Driven Design prensiplerine uygun olarak geliştirilmiştir.

## Özellikler

- **gRPC API:** Yüksek performanslı RPC iletişimi (`SendNotification`, `GetNotifications`, `MarkAsRead`, `GetUnreadCount`, `StreamNotifications`).
- **Couchbase Entegrasyonu:** TTL stratejisi, N1QL sorguları ve indeksleme yapısıyla optimize edilmiş veri saklama.
- **Clean Architecture:** Domain, Repository, Usecase ve Delivery(gRPC) katmanları ile ayrıştırılmış yapı.
- **Canlı Bildirimler (Bonus):** `StreamNotifications` ile Server-Side Streaming desteği.
- **Rate Limiting (Bonus):** Token-Bucket algoritması tabanlı gRPC Unary ve Stream Interceptor.
- **Prometheus Metrikleri (Bonus):** `/metrics` endpoint'i üzerinden RPC çağrı sayısı, hata sayısı ve gecikme histogramları izlenebilir.
- **Graceful Shutdown & Context Propagation:** Uygulamanın güvenli şekilde durdurulması ve istek iptallerinin tüm katmanlara yayılması.

## Gereksinimler

- Go 1.22+
- Docker ve Docker Compose
- `protoc` (Protocol Buffers Compiler) - Go kodlarını derlemek için
- `make` aracı

## Başlangıç ve Çalıştırma

### 1. Proto Dosyalarını Derleme

Öncelikle gRPC stub'larını ve Go kodlarını `proto/notification.proto` dosyasından oluşturmalısınız. (Not: Hazır generate edilmiş kodlar reponun içinde `gen/` dizininde bulunmaktadır. İsterseniz bu adımı atlayabilirsiniz).

```bash
make proto
```

### 2. Docker Compose ile Tüm Sistemi Ayağa Kaldırma (Couchbase + App)

Servisi ve Couchbase'i birlikte başlatmak için:

```bash
make up
```
*Bu işlem Couchbase imajını (enterprise-7.2.2) ve Go mikroservisini build edip ayağa kaldıracaktır.*
*Couchbase Dashboard: http://localhost:8091 (Kullanıcı: Administrator, Şifre: password)*

### 3. Couchbase İndekslerini Oluşturma

Sistem ayağa kalktıktan sonra, N1QL sorgularının hızlı çalışabilmesi için indekslerin oluşturulması gerekir. Bunun için:

```bash
make cluster-setup
```

Alternatif olarak, `deploy/indexes.n1ql` içindeki sorguları Couchbase Query Dashboard üzerinden de çalıştırabilirsiniz.

### 4. Lokal Olarak (Docker Dışında) Çalıştırma

Geliştirme sırasında servisi doğrudan Go ile çalıştırmak isterseniz:

```bash
make run
```
*(Couchbase'in arkada çalışıyor olduğundan ve çevre değişkenlerinin doğru ayarlandığından emin olun.)*

### 5. Testleri Çalıştırma

Unit testleri (MockRepository üzerinden) koşturmak için:

```bash
make test
```

## Python Seed Script Kullanımı (Bonus)

Python ile oluşturulmuş basit bir test/seed script'i `scripts/seed.py` içerisinde bulunmaktadır. Bu script, servise sahte bildirimler gönderir, listeler ve okundu olarak işaretler.

Çalıştırmak için:
```bash
cd scripts
pip install grpcio grpcio-tools
# Proto stub'larını python için generate et:
python -m grpc_tools.protoc -I../proto --python_out=. --grpc_python_out=. ../proto/notification.proto
# Script'i çalıştır:
python seed.py
```

## Mimari Kararlar ve Trade-off'lar

1. **Clean Architecture:** Kod tabanı; Core Domain (Varlıklar ve Arayüzler), Usecase (İş Mantığı), Repository (Couchbase entegrasyonu) ve Delivery (gRPC Handler) olarak ayrıldı. Bu sayede Couchbase bağımlılığı minimumda tutuldu. Unit testlerde Couchbase yerine in-memory `MockRepository` kullanıldı.
2. **Couchbase & Document Design:** Bildirim belgeleri `notification::{uuid}` key formatıyla kaydedildi. Eski bildirimlerin diskte yer kaplamaması için insert işlemi sırasında `gocb.UpsertOptions{Expiry: 90 * 24 * time.Hour}` ile 90 günlük TTL (Time-To-Live) tanımlandı. Okunmamış ve tarih sıralı veriler için Custom N1QL index'leri oluşturuldu.
3. **Streaming (Fan-out):** `StreamNotifications` metodu için in-memory bir channel fan-out yapısı kuruldu. *Trade-off:* Microservice yatayda ölçeklendiğinde (scale-out) in-memory fan-out çalışmayacaktır; production ortamında bu katmanın Redis Pub/Sub veya Kafka gibi bir Message Broker ile değiştirilmesi gerekir.
4. **Rate Limiting:** gRPC Interceptor olarak yazılan Token Bucket algoritması şu an in-memory çalışmaktadır. Multi-instance durumlarda Redis gibi bir merkezi store'a taşınmalıdır. Kullanıcı bazlı limitlerin (örn. bir kullanıcıya ait bucket'ların) RAM'i şişirmemesi için background worker (cleanup) ile kullanılmayan (idle) bucket'ların periyodik olarak silinmesi sağlandı.
5. **Pagination:** `GetNotifications` RPC'sinde basit bir "Offset/Limit" sayfasılama yaklaşımı kullanıldı. *Trade-off:* Çok büyük verilerde OFFSET yavaştır (Deep Pagination problemi). Daha iyi bir çözüm, Cursor tabanlı (örn: `created_at` timestamp üzerinden) sayfalama (Keyset Pagination) kullanmaktır, ancak case study kapsamı için basit ve yeterli olan offset tercih edilmiştir.

## Metrikler

Servis `/metrics` endpoint'inde Prometheus formatında şu metrikleri yayınlar:
- `notification_rpc_calls_total` (Method bazlı çağrı sayısı)
- `notification_rpc_errors_total` (Method bazlı hata sayısı)
- `notification_rpc_duration_seconds` (Histogram şeklinde gecikme bilgileri)
