package handler

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/timamuradev01-dot/go-samurai-store/backend/internal/database"
)

// --- 1. 型定義（struct） ---
// お気に入り登録リクエストの構造体
type AddFavoriteRequest struct {
	ProductID int `json:"productId" binding:"required"`
}

// --- 2. ハンドラ定義 ---

// お気に入り商品一覧を返す関数
func ListFavoritesHandler(c *gin.Context) {

	// HTTPリクエストのコンテキストからユーザー情報を取得する
	userClaims, exists := c.Get("user")
	if !exists {
		log.Println("ListFavoritesHandler: ユーザー情報がコンテキストにありません")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "ログインが必要です"})
		return
	}
	claims, ok := userClaims.(*JWTCustomClaims) // auth.goファイルで定義した型
	if !ok {
		log.Println("ListFavoritesHandler: ユーザー情報の型アサーションに失敗しました")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
		return
	}
	userID := claims.UserID

	// データベース接続を取得する
	db := database.GetDB()

	// お気に入り商品一覧を取得するSQL文を準備する
	query := `SELECT
				p.id,
				p.name,
				p.price,
				p.stock,
				p.image_url,
				p.updated_at
			FROM products AS p
			INNER JOIN favorites AS f ON p.id = f.product_id 
			WHERE f.user_id = ?`
	// ?の部分に変数userIDが挿入される

	// SQL文を実行する
	rows, err := db.Query(query, userID)
	if err != nil {
		log.Printf("お気に入り商品一覧の取得エラー: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
		return
	}
	defer rows.Close()

	// お気に入り商品一覧データを格納するスライス
	products := []ProductListItem{}

	// SQL文の実行結果をスキャンする
	for rows.Next() {
		var p ProductListItem
		// image_urlカラムがNULLの場合に対応するため、sql.NullString型の変数imageUrlを用意する
		var imageUrl sql.NullString
		// 取得したデータをProductListItem構造体のフィールドにマッピングする
		// image_urlカラムは変数imageUrlにスキャンする
		if err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Price,
			&p.Stock,
			&imageUrl,
			&p.UpdatedAt,
		); err != nil {
			log.Printf("お気に入り商品一覧のスキャンエラー: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
			return
		}
		// 変数imageUrlがNULLでない場合にのみ、ProductListItem構造体のImageURLフィールドに値をセットする
		if imageUrl.Valid {
			p.ImageURL = &imageUrl.String
		}
		products = append(products, p)
	}
	if err = rows.Err(); err != nil {
		log.Printf("お気に入り商品一覧データ取得中の行エラー: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
		return
	}

	// JSONとしてレスポンスを返す
	c.JSON(http.StatusOK, products)
}

// 商品をお気に入りに追加する関数
func AddFavoriteHandler(c *gin.Context) {
	// HTTPリクエストボディをAddFavoriteRequest構造体にバインドする
	// 必須項目や形式が異なる場合はエラーを返す
	var req AddFavoriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("お気に入り登録リクエストのバインドエラー: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "お気に入り登録する商品IDの取得に失敗しました"})
		return
	}


	// HTTPリクエストのコンテキストからユーザー情報を取得する
	userClaims, exists := c.Get("user")
	if !exists {
		log.Println("AddFavoriteHandler: ユーザー情報がコンテキストにありません")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "ログインが必要です"})
		return
	}
	claims, ok := userClaims.(*JWTCustomClaims) // auth.goファイルで定義した型
	if !ok {
		log.Println("AddFavoriteHandler: ユーザー情報の型アサーションに失敗しました")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
		return
	}
	userID := claims.UserID

	// データベースにお気に入りの登録状況を問い合わせる
	db := database.GetDB()
	query := `
		SELECT count(*) FROM favorites
		WHERE product_id = ?
		AND user_id = ?
	`
	var count int
	row := db.QueryRow(query, req.ProductID, userID)
	err := row.Scan(&count)

	// QueryRow()メソッド自体のエラーもチェックする（DB接続エラーなど）
	if err != nil {
		log.Printf("お気に入り状況チェックエラー: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
		return
	}
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "お気に入りは既に登録されています"})
		return
	}

	// データベースにお気に入りを登録する
	query = `
		INSERT INTO favorites (product_id, user_id)
		VALUES (?, ?)
	`
	_, err = db.Exec(query, req.ProductID, userID)
	if err != nil {
		log.Printf("お気に入り登録エラー: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "お気に入り登録に失敗しました"})
		return
	}

	// 登録成功のレスポンスを返す
	c.JSON(http.StatusCreated, gin.H{"message": "お気に入り登録しました"})
}

// 特定の商品がお気に入りに登録済みかどうか確認する関数
func GetFavoriteStatusHandler(c *gin.Context) {
	// パスパラメータ（:id）から「商品ID」を取得する
	productIDStr := c.Param("id")
	productID, err := strconv.Atoi(productIDStr)
	if err != nil {
		log.Printf("不正な商品ID形式です (お気に入り状況取得): %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "商品IDが不正です"})
		return
	}

	// HTTPリクエストのコンテキストからユーザー情報を取得する
	userClaims, exists := c.Get("user")
	if !exists {
		log.Println("GetFavoriteStatusHandler: ユーザー情報がコンテキストにありません")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "ログインが必要です"})
		return
	}
	claims, ok := userClaims.(*JWTCustomClaims) // auth.goファイルで定義した型
	if !ok {
		log.Println("GetFavoriteStatusHandler: ユーザー情報の型アサーションに失敗しました")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
		return
	}
	userID := claims.UserID

	// データベースにお気に入りの登録状況を問い合わせる
	db := database.GetDB()
	query := `
		SELECT count(*) FROM favorites
		WHERE product_id = ?
		AND user_id = ?
	`
	var count int
	row := db.QueryRow(query, productID, userID)
	err = row.Scan(&count)

	// QueryRow()メソッド自体のエラーもチェックする（DB接続エラーなど）
	if err != nil {
		log.Printf("お気に入り状況チェックエラー: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
		return
	}
		favoriteStatus := count > 0

	// 登録成功のレスポンスを返す
	c.JSON(http.StatusOK, gin.H{"isFavorite": favoriteStatus})
}

// 商品をお気に入りから削除する関数
func RemoveFavoriteHandler(c *gin.Context) {
	// パスパラメータ（:id）から「商品ID」を取得する
	productIDStr := c.Param("id")
	productID, err := strconv.Atoi(productIDStr)
	if err != nil {
		log.Printf("不正な商品ID形式です (お気に入り情報): %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "商品IDが不正です"})
		return
	}

	// HTTPリクエストのコンテキストからユーザー情報を取得する
	userClaims, exists := c.Get("user")
	if !exists {
		log.Println("RemoveFavoriteHandler: ユーザー情報がコンテキストにありません")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "ログインが必要です"})
		return
	}
	claims, ok := userClaims.(*JWTCustomClaims) // auth.goファイルで定義した型
	if !ok {
		log.Println("RemoveFavoriteHandler: ユーザー情報の型アサーションに失敗しました")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
		return
	}
	userID := claims.UserID

	// データベースからお気に入り情報を削除する
	db := database.GetDB()
	deleteQuery := `
		DELETE FROM favorites
		WHERE product_id = ?
		AND user_id = ?
	`
	_, err = db.Exec(deleteQuery, productID, userID)
	if err != nil {
		log.Printf("お気に入り削除エラー (ID=%d): %v", productID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
		return
	}

	// 削除成功のレスポンスを返す
	c.JSON(http.StatusOK, gin.H{"message": "お気に入りを削除しました"})
}
