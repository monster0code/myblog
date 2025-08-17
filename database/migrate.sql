-- 数据库迁移脚本：添加用户个人资料字段
-- 执行前请备份数据库

USE myblog;

-- 检查字段是否存在，如果不存在则添加
-- 添加个人签名字段
SET @sql = (SELECT IF(
    (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS 
     WHERE TABLE_SCHEMA = 'myblog' 
     AND TABLE_NAME = 'users' 
     AND COLUMN_NAME = 'signature') = 0,
    'ALTER TABLE users ADD COLUMN signature TEXT AFTER bio',
    'SELECT "signature column already exists" as message'
));
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加昵称字段
SET @sql = (SELECT IF(
    (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS 
     WHERE TABLE_SCHEMA = 'myblog' 
     AND TABLE_NAME = 'users' 
     AND COLUMN_NAME = 'nickname') = 0,
    'ALTER TABLE users ADD COLUMN nickname VARCHAR(50) AFTER signature',
    'SELECT "nickname column already exists" as message'
));
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加个人描述字段
SET @sql = (SELECT IF(
    (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS 
     WHERE TABLE_SCHEMA = 'myblog' 
     AND TABLE_NAME = 'users' 
     AND COLUMN_NAME = 'description') = 0,
    'ALTER TABLE users ADD COLUMN description TEXT AFTER nickname',
    'SELECT "description column already exists" as message'
));
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加GitHub链接字段
SET @sql = (SELECT IF(
    (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS 
     WHERE TABLE_SCHEMA = 'myblog' 
     AND TABLE_NAME = 'users' 
     AND COLUMN_NAME = 'github') = 0,
    'ALTER TABLE users ADD COLUMN github VARCHAR(255) AFTER description',
    'SELECT "github column already exists" as message'
));
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加RSS链接字段
SET @sql = (SELECT IF(
    (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS 
     WHERE TABLE_SCHEMA = 'myblog' 
     AND TABLE_NAME = 'users' 
     AND COLUMN_NAME = 'rss') = 0,
    'ALTER TABLE users ADD COLUMN rss VARCHAR(255) AFTER github',
    'SELECT "rss column already exists" as message'
));
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加音乐链接字段
SET @sql = (SELECT IF(
    (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS 
     WHERE TABLE_SCHEMA = 'myblog' 
     AND TABLE_NAME = 'users' 
     AND COLUMN_NAME = 'music') = 0,
    'ALTER TABLE users ADD COLUMN music VARCHAR(255) AFTER rss',
    'SELECT "music column already exists" as message'
));
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加Bilibili链接字段
SET @sql = (SELECT IF(
    (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS 
     WHERE TABLE_SCHEMA = 'myblog' 
     AND TABLE_NAME = 'users' 
     AND COLUMN_NAME = 'bilibili') = 0,
    'ALTER TABLE users ADD COLUMN bilibili VARCHAR(255) AFTER music',
    'SELECT "bilibili column already exists" as message'
));
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 更新管理员用户的个人资料信息
UPDATE users 
SET 
    nickname = 'Echo',
    signature = '天行健,君子以自强不息',
    description = '重度精神内耗患者',
    avatar = '/images/avatar.jpg',
    github = 'https://github.com/echo',
    rss = '/rss',
    music = 'https://music.163.com',
    bilibili = 'https://space.bilibili.com/echo'
WHERE username = 'admin' AND role = 'admin';

-- 显示更新结果
SELECT 'Migration completed successfully!' as status; 