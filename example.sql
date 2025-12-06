-- 确保 pgcrypto 扩展已安装（用于生成随机 UUID）
-- CREATE EXTENSION IF NOT EXISTS "pgcrypto";
-- 如果您的环境不允许 CREATE EXTENSION，可以手动输入UUID
CREATE OR REPLACE FUNCTION product.generate_random_price()
RETURNS NUMERIC AS $$
SELECT (floor(random() * 100000) / 100) + 100.00; -- 价格范围 100.00 到 1000.00
$$ LANGUAGE sql IMMUTABLE;

SELECT proname, pronamespace::regnamespace
FROM pg_proc
WHERE proname = 'generate_random_price';

-- 辅助函数：随机生成 UUID (用于 merchant_id)
CREATE OR REPLACE FUNCTION generate_random_uuid()
RETURNS uuid AS $$
SELECT gen_random_uuid();
$$ LANGUAGE sql;

-- 辅助函数：随机选择一个商品状态 (用于 status)
CREATE OR REPLACE FUNCTION get_random_status()
RETURNS product.product_status AS $$
SELECT (
    ARRAY['active', 'active', 'active', 'pending_review', 'inactive', 'draft']::product.product_status[]
)[floor(random() * 6) + 1];
$$ LANGUAGE sql IMMUTABLE;

-- 辅助函数：随机生成价格 (用于 price)
CREATE OR REPLACE FUNCTION generate_random_price()
RETURNS NUMERIC AS $$
SELECT (floor(random() * 100000) / 100) + 100.00; -- 价格范围 100.00 到 1000.00
$$ LANGUAGE sql IMMUTABLE;

SET search_path to product;

-- 插入 30 个新的模拟商品
INSERT INTO product.products (
    name, description, price, status, merchant_id, category_id, category_name, cover_image, attributes, sales_count, rating_score
)
SELECT
    -- 商品名称
    '模拟商品 ' || i AS name,
    -- 描述
    '这是第 ' || i || ' 个测试商品，用于测试 Gorse 推荐系统的数据量。' AS description,
    -- 价格
    generate_random_price() AS price,
    -- 状态
    get_random_status() AS status,
    -- 商家ID (使用固定的几个UUID，模拟多个商家)
    (
        ARRAY['550e8400-e29b-41d4-a716-446655440003',
             '550e8400-e29b-41d4-a716-446655440004',
             '550e8400-e29b-41d4-a716-446655440005']::uuid[]
    )[floor(random() * 3) + 1] AS merchant_id,
    -- 分类ID (1, 2, 3 之间随机)
    (floor(random() * 3) + 1)::int AS category_id,
    -- 分类名称
    (
        ARRAY['手机数码', '电脑办公', '家居用品']
    )[floor(random() * 3) + 1] AS category_name,
    -- 封面图片
    'https://example.com/images/sim-' || i || '-cover.jpg' AS cover_image,
    -- JSONB 属性
    jsonb_build_object(
        '版本', 'V' || (i % 5 + 1),
        '内存', (
            ARRAY['8GB', '16GB', '32GB']
        )[floor(random() * 3) + 1]
    ) AS attributes,
    -- 销量
    (floor(random() * 500))::int AS sales_count,
    -- 评分
    (floor(random() * 50) / 10.0)::decimal(2, 1) AS rating_score
FROM generate_series(6, 35) AS i; -- 从第6个ID开始，插入30条到第35个ID
