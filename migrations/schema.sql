-- 登录身份与权限的唯一数据源
-- single source of login identity and roles
CREATE TABLE users (
    -- 供 sessions.user_id 等外键稳定引用
    -- referenced by foreign keys such as sessions.user_id
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    -- 统一小写使登录不区分大小写；限制 2~20 字符保证链接中用户名可读
    -- lowercased so login is case-insensitive; 2-20 chars keeps handles readable in URLs
    username TEXT NOT NULL UNIQUE CHECK (length(username) BETWEEN 2 AND 20 AND username = lower(username)),

    -- 与用户名分离，便于使用中文昵称且修改昵称不影响登录
    -- separate from username so it can be Chinese and edited without changing login identity
    nickname TEXT NOT NULL CHECK (length(nickname) BETWEEN 1 AND 20),

    -- 存哈希使数据库泄露也无法得到可用密码；输出定长故不限长度
    -- hashed so a database leak does not expose usable passwords; fixed output needs no limit
    password_hash TEXT NOT NULL,

    -- 权限只有两级；CHECK 拦截拼写错误，防止意外授予错误权限
    -- only two permission levels exist; CHECK rejects typos that would silently grant wrong access
    role TEXT NOT NULL CHECK (role IN ('admin', 'user')),

    -- 统一存 UTC，保证跨时区排序一致
    -- stored in UTC so ordering stays consistent across timezones
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

-- 唯一站长兜底：role='admin' 最多一行，即使程序写错也造不出第二个站长
-- single-admin guard: at most one row with role='admin', even if code is buggy
CREATE UNIQUE INDEX idx_users_single_admin ON users (role) WHERE role = 'admin';

-- 保存登录状态，使后续请求无需再次携带密码
-- keeps login state so later requests need no password again
CREATE TABLE sessions (
    -- 存哈希使泄露后无法直接冒用；每个 token 一行
    -- storing the hash means a leak cannot be replayed as a valid cookie; unique per token
    token_hash TEXT NOT NULL PRIMARY KEY,

    -- 级联删除，避免删用户后残留无主会话
    -- CASCADE so deleting a user cannot leave orphaned sessions behind
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,

    -- 限制有效期，降低会话被盗后的危害
    -- a bound lifetime limits the damage of a stolen session
    expires_at TEXT NOT NULL
);

-- 按用户查会话：刷新与登出需要快速定位，避免全表扫描
-- sessions by user: refresh and logout must find them without a full scan
CREATE INDEX idx_sessions_user_id ON sessions (user_id);
