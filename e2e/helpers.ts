import { expect, type Page } from "@playwright/test";

export const APP = "http://localhost:8787";
export const ADMIN = "http://localhost:8788";

export type Post = { title: string; body: string; publishedAt: string };

// 記事はテスト間で共有される D1 に残るので、タイトルを毎回変えて区別する。
export const unique = (name: string) => `${name} ${crypto.randomUUID().slice(0, 8)}`;

export async function fillPost(page: Page, post: Post) {
	await page.getByLabel("タイトル").fill(post.title);
	await page.getByLabel("公開日").fill(post.publishedAt);
	await page.getByLabel("本文").fill(post.body);
}

// 管理サイトで記事を作り、ID を返す。終わると編集画面が開いている。
export async function createPost(page: Page, post: Partial<Post> = {}): Promise<string> {
	await page.goto(`${ADMIN}/posts/new`);
	await fillPost(page, { title: unique("記事"), body: "本文", publishedAt: "2027-01-01", ...post });
	await page.getByRole("button", { name: "保存" }).click();
	await expect(page.getByRole("status")).toHaveText("保存しました");
	return new URL(page.url()).pathname.split("/")[2];
}
