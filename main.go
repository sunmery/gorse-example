package main

import (
	"context"
	"fmt"
	"log"
	"time"

	client "github.com/gorse-io/gorse-go"
)

// Gorse 服务的 API 地址和密钥
const (
	gorseAPIURL = "http://apikv.com:8088" // Gorse 服务的 API 端口
	apiKey      = "msdnmmi,."             // 替换为您的实际 API 密钥
)

var (
	// 假设我们有 35 个商品，从 item_P101 到 item_P135
	simulatedItemIDs = generateItemIDs(1, 35)
)

func generateItemIDs(start, end int) []string {
	var ids []string
	for i := start; i <= end; i++ {
		ids = append(ids, fmt.Sprintf("item_P%03d", i))
	}
	return ids
}

func main() {
	gorseClient := client.NewGorseClient(gorseAPIURL, apiKey)

	// ------------------------------------
	// 1. 导入 10 个模拟用户
	// ------------------------------------
	ctx := context.Background()
	log.Println("--- 导入模拟用户 ---")
	for i := 1; i <= 10; i++ {
		// --- 修正部分：将布尔逻辑转换为字符串 ---
		cityLabel := "其他"
		if i%2 == 0 {
			cityLabel = "Shanghai"
		}

		vipLabel := "False"
		if i%3 == 0 {
			vipLabel = "True"
		}
		userID := fmt.Sprintf("sim_user_%02d", i)
		user := client.User{
			UserId: userID,
			Labels: map[string]interface{}{
				"city": cityLabel,
				"vip":  vipLabel,
			},
			Comment: "Simulated test user for cold start.",
		}
		if _, err := gorseClient.InsertUser(ctx, user); err != nil {
			log.Printf("导入用户 %s 失败: %v", userID, err)
		} else {
			log.Printf("成功导入用户: %s", userID)
		}
	}

	// ------------------------------------
	// 2. 导入 100 条模拟反馈
	// ------------------------------------
	log.Println("--- 导入 100 条模拟反馈 ---")
	var feedbacks []client.Feedback
	feedbackTypes := []string{"click", "view", "buy"}

	for i := 0; i < 100; i++ {
		// 随机选择一个用户和商品
		userID := fmt.Sprintf("sim_user_%02d", (i%10)+1)
		itemID := simulatedItemIDs[i%len(simulatedItemIDs)]
		fType := feedbackTypes[i%3]

		// 生成递减的时间戳，模拟历史数据
		timestamp := time.Now().Add(-time.Duration(i) * time.Minute)

		feedbacks = append(feedbacks, client.Feedback{
			FeedbackType: fType,
			UserId:       userID,
			ItemId:       itemID,
			Timestamp:    timestamp,
		})
	}

	// 批量插入反馈
	if result, err := gorseClient.InsertFeedback(ctx, feedbacks); err != nil {
		log.Fatalf("批量导入反馈失败: %v", err)
	} else {
		log.Printf("成功批量导入反馈，影响行数: %d", result.RowAffected)
	}

	// ------------------------------------
	// 3. 再次尝试获取推荐结果
	// ------------------------------------
	// 等待 10 秒，让 Gorse 完成数据写入和预处理 (模型训练可能需要更久)
	time.Sleep(10 * time.Second)

	recommendations, err := gorseClient.GetRecommend(ctx, "sim_user_01", "", 10, 1)
	if err != nil {
		log.Fatalf("获取推荐列表失败: %v", err)
	}

	fmt.Println("\n--- 第二次推荐结果 (用户: sim_user_01) ---")
	if len(recommendations) == 0 {
		fmt.Println("模型仍在训练中，暂无结果。请稍后再次尝试。")
	} else {
		for i, itemID := range recommendations {
			fmt.Printf("%d. 商品ID: %s\n", i+1, itemID)
		}
	}
}
