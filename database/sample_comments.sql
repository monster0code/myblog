-- 示例评论数据
-- 注意：需要先有用户和文章数据

-- 插入示例评论
INSERT INTO comments (content, article_id, user_id, created_at, updated_at) VALUES
('这篇文章写得很好，对我很有帮助！', 1, 1, NOW(), NOW()),
('感谢分享，学到了很多新知识', 1, 2, NOW(), NOW()),
('内容很详细，期待更多类似的文章', 2, 1, NOW(), NOW()),
('这个教程很实用，谢谢作者', 2, 2, NOW(), NOW()),
('写得非常清楚，很容易理解', 3, 1, NOW(), NOW());

-- 插入回复评论
INSERT INTO comments (content, article_id, user_id, parent_id, created_at, updated_at) VALUES
('谢谢你的支持！', 1, 1, 1, NOW(), NOW()),
('不客气，继续加油！', 1, 2, 2, NOW(), NOW()); 