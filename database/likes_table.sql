-- 创建点赞表
CREATE TABLE IF NOT EXISTS likes (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT NOT NULL,
    article_id INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    -- 外键约束
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (article_id) REFERENCES articles(id) ON DELETE CASCADE,
    
    -- 唯一约束，确保用户不能重复点赞同一篇文章
    UNIQUE KEY unique_user_article (user_id, article_id)
);

-- 为articles表添加like_count字段（如果不存在）
ALTER TABLE articles ADD COLUMN IF NOT EXISTS like_count INT DEFAULT 0;

-- 创建索引以提高查询性能
CREATE INDEX idx_likes_user_id ON likes(user_id);
CREATE INDEX idx_likes_article_id ON likes(article_id);
CREATE INDEX idx_likes_created_at ON likes(created_at); 