// package main は「実行できるプログラム」であることを表す。
// Go は起動すると、この package の main() から処理を始める。
package main

import (
	"log"
	"net/http" // 標準ライブラリの HTTP サーバー機能
)

// healthHandler は /health へのリクエストを処理するハンドラー。
// w にレスポンスを書き込み、r はリクエストの内容（今回は使わないので _ にしている）。
// サーバーが動いているかを確認する用途で、Rails の routes + controller の action に近い。
func healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok")) // 戻り値（書いたバイト数とエラー）は使わないので捨てている
}

// main はプログラムの入口。air がビルドした実行ファイルを動かすと、ここから始まる。
func main() {
	// ルーティング: /health へのアクセスを healthHandler に渡す
	http.HandleFunc("/health", healthHandler)

	log.Println("listening on :8080")

	// ポート 8080 でサーバーを起動する。
	// 通常は止まらずに待ち続けるので、戻ってくるのは起動失敗などのエラー時だけ。
	// 第2引数 nil は「上で登録したルーティングを使う」という意味。
	// エラーが返ったら log.Fatal がメッセージを出してプログラムを終了する。
	log.Fatal(http.ListenAndServe(":8080", nil))
}
