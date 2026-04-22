### 概要
- IoTのボタンを押したとき、LINEに通知を送る
- おじいちゃんに持たせて、何かあったときボタンを押してもらう

### 使用技術
- Go
- LINE API
- Cloud Run
- [ko](https://ko.build/)
- [SORACOM LTE-M Button for Enterprise](https://soracom.jp/store/5206/)

### インフラ
ボタン -> SORACOM Funk -> Cloud Run -> LINE API

### デプロイ
> export KO_DOCKER_REPO="asia-northeast1-docker.pkg.dev/${PROJECT_ID}/ko"  
> ko build ./
