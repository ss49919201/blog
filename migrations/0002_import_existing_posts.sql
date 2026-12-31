-- これまでコードに直接書いていた記事を、同じ ID（= 同じ URL）で移す。
INSERT INTO posts (id, title, body, published_at) VALUES
  ('d290f1ee-6c54-4b01-90e6-d701748f0851', 'Hono を使ってみた', 'Hono は軽量な Web フレームワークです。', '2026-01-10'),
  ('e9c1a9c0-8b3f-4e7a-9c3a-1a2b3c4d5e6f', 'Cloudflare Workers で Blog を作る', 'Cloudflare Workers と Hono でシンプルなブログを構築します。', '2026-02-15');
