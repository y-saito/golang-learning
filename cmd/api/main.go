package main

import (
	"encoding/json"
	"log"
	"net/http"

	"golang-learning/internal/config"
)

func main() {
	settings := config.Load()
	mux := http.NewServeMux()

	/*

	1. ルーティングの設定 (mux.HandleFunc)
	mux.HandleFunc(settings.APIPrefix+"/health", ...)
	
	mux: ルーター（マルチプレクサ）と呼ばれるオブジェクトです。Node.jsの app や、Laravelの Route に相当します。
	HandleFunc: 「このパスに来たら、この関数を実行してね」と登録するメソッドです。
	settings.APIPrefix + "/health": 実行されるURLパスです。例えばPrefixが /api/v1 なら、/api/v1/health というURLになります。

	2. * (アスタリスク) は「実物じゃなくて住所」
	*http.Request の * は、**「ポインタ」**という印です。

	なぜ * が必要なのか？
	http.Request というのは、ユーザーが送ってきた巨大なデータ（URL、ヘッダー、クッキー、投稿内容など）が詰まった重たい「箱」です。

	* なしの場合: 関数を呼ぶたびに、その巨大な箱を丸ごとコピーして渡そうとします。メモリの無駄遣いです。

	* ありの場合: 箱そのものではなく、箱が置いてある**「メモリ上の住所（番地）」**だけを渡します。

	PHP / Node.js の感覚で言うと？
	実は、JSのオブジェクトやPHPのクラスインスタンスを渡すとき、裏側ではこれと同じこと（参照渡し）が自動で行われています。

	Goの場合は、**「これは重たいデータだから、コピーじゃなくて住所（ポインタ）でやり取りするよ！」**ということを、プログラマが明示的に * を書いて宣言しなければならないルールなのです。

	3. _ (アンダースコア) は「名前はいらない」という意思表示
	Goには**「宣言した変数は必ず使わなければならない。使わないならコンパイルエラーにする」**という鉄の掟があります。

	なぜ名前を捨てるのか？
	今回の HandleFunc という機能は、ルール上「引数を2つ（書き込み用とリクエスト用）受け取る関数」を渡さなければならないと決まっています。

	// 本当はこう書きたいけど...
	func(w http.ResponseWriter, r *http.Request) {
		// r を一度も使わないと、Goのコンパイラに「rが未使用だぞ！」と怒られる
	}

	しかし、今回の「ヘルスチェック（生存確認）」では、「どんなリクエストが来たか」を見る必要がありません。ただ「OK」と返せればいいだけです。
	そこで、_（ブランク識別子） の出番です。
	「引数の2番目にはデータ（住所）が入ってくるのは分かってるよ」
	「でも、この関数の中では使わないから、名前（変数名）は付けないでおくね」
	という、コンパイラに対する「黙らせるためのテクニック」です。これが**「名前を捨てる」**の正体です。

	4. イメージ図
	w: レスポンスを書くためのペン。使うので名前がある。
	_: リクエスト情報の入った書類。読まないのでシュレッダー（名前なし）に直行させている。
	*: 書類そのものを持ち運ぶのではなく、「あそこの机（住所）に書類があるよ」というメモを渡している状態。

	まとめると
	_ *http.Request は、
	「リクエストデータがある場所（*）は分かってるけど、今回は中身を見ないから名前は付けない（_）よ」
	という意味になります。
	この中には、ユーザーのIPアドレス、ブラウザの種類（User-Agent）、巨大なCookieなど、大量のデータが入っています。
	\*（ポインタ）を使わずに「実物コピー」を渡していたら、リクエストが来るたびにメモリをドカ食いしてしまいますが、「住所（数バイト）」を渡すだけなので、Goのサーバーは爆速で動けるのです。
	*/
	mux.HandleFunc(settings.APIPrefix+"/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
		/*
		JSONエンコード
		ここが一番Goらしい部分です。

		map[string]string{"status": "ok"}:
		前回の復習ですね。「キーが文字列、値も文字列の連想配列」を作っています。
		JSなら { status: "ok" }、PHPなら ['status' => 'ok'] です。

		json.NewEncoder(w):
		「w（レスポンスの書き込み先）に向かって、JSONを流し込むための機械」を準備しています。

		.Encode(...):
		先ほどのマップをJSONに変換して、そのまま w に流し込みます。

		なぜ _ = がついているの？
		Encode メソッドは、書き込みに失敗した時にエラー（error）を返します。本来はエラーチェックすべきですが、ここでは「ヘルスチェックだし、失敗してもいい（無視する）」という意味で、わざとエラーを捨てています。

		Node.js / PHP の感覚との違いNode.jsやPHPは「何でも入れられる箱」ですが、Goは「ラベルと中身の組み合わせが決まっている専用棚」です。
		言語書き方感覚
		
		Node.js{ "status": "ok" } //とりあえずオブジェクト。何でも入る。
		PHP["status" => "ok"] //とりあえず配列。何でも入る。
		Gomap[string]string{"status": "ok"} //文字列ラベルの先に、文字列しか入らない棚。
		
		ちょっとした違和感の正体：他の言語だと「キー」の型をわざわざ指定しませんよね。
		でもGoは、キーが string なのか int なのかも厳格に決めないと気が済まないのです。
		まとめるとmap[string]string は、「文字列で検索して、文字列を返すマップだよ！」と、
		コンピュータに自己紹介しているようなものです。
		もしこれが、map[string]*user.Userだったら、**「文字列で検索して、Userさんの住所（ポインタ）を返すマップだよ！」**という意味になります。
		*/
	})

	addr := ":" + settings.Port
	log.Printf("%s v%s listening on %s", settings.AppName, settings.AppVersion, addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
