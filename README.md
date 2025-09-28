# Server Performance Tracker

Bu uygulama, sunucu performansını izlemek için geliştirilmiş basit bir web API ve dashboard sunar. Python (Flask ve psutil) ile yazılmıştır.

## Özellikler
- CPU, bellek, disk ve ağ istatistiklerini JSON olarak sunar
- Son 10 isteğin geçmişini ve zaman damgasını tutar (`/history`)
- Uygulamanın çalışma süresini (uptime) gösterir
- Anlık metrikleri gösteren basit bir HTML dashboard (`/`)

## Kurulum
1. Gerekli paketleri yükleyin:
   ```bash
   pip install -r requirements.txt
   ```
2. Uygulamayı başlatın:
   ```bash
   python3 app.py
   ```

## Kullanım
- Anlık metrikler (JSON): [http://localhost:8080/metrics](http://localhost:8080/metrics)
- Son 10 isteğin geçmişi: [http://localhost:8080/history](http://localhost:8080/history)
- Dashboard (HTML): [http://localhost:8080/](http://localhost:8080/)

## Geliştirme
- `app.py` dosyasını düzenleyerek yeni özellikler ekleyebilirsiniz.
- Flask ve psutil dökümantasyonlarına göz atabilirsiniz.

## Lisans
MIT
