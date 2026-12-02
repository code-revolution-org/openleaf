-- 用户表：存储账号信息。
CREATE TABLE users (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    username      TEXT NOT NULL UNIQUE CHECK (length(username) BETWEEN 2 AND 20 AND username = lower(username)), -- 创建前统一转小写；2~20字符，仅小写字母、数字、下划线
    nickname      TEXT NOT NULL CHECK (length(nickname) BETWEEN 1 AND 20), -- 页面上显示的名字，1~20字符
    password_hash TEXT NOT NULL,        -- 密码经 Argon2 哈希后的字符串，绝不存明文；哈希输出固定长度，无需限制
    role          TEXT NOT NULL CHECK (role IN ('admin', 'user')), -- 'admin'（站长）或 'user'（普通用户）
    created_at    TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')) -- 注册时间（UTC）
);

-- 唯一站长兜底：role='admin' 最多一行，即使程序写错也造不出第二个站长
CREATE UNIQUE INDEX idx_users_single_admin ON users (role) WHERE role = 'admin';
