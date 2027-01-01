-- body（Markdown）を変換した HTML。admin が保存時に書き込み、app はこれをそのまま表示する。
ALTER TABLE posts ADD COLUMN body_html TEXT NOT NULL DEFAULT '';
