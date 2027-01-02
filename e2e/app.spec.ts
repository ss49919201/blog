import { expect, test } from "@playwright/test";
import { APP, createPost, unique } from "./helpers";

test("一覧は公開日の新しい順に並ぶ", async ({ page }) => {
	const suffix = unique("並び順");
	for (const publishedAt of ["2026-12-01", "2026-12-31", "2026-12-15"]) {
		await createPost(page, { title: `${publishedAt} ${suffix}`, publishedAt });
	}
	await page.goto(APP);
	await expect(page.locator(".title").filter({ hasText: suffix })).toHaveText([
		`2026-12-31 ${suffix}`,
		`2026-12-15 ${suffix}`,
		`2026-12-01 ${suffix}`,
	]);
});

test("一覧から記事を開き、一覧に戻れる", async ({ page }) => {
	const title = unique("詳細");
	const id = await createPost(page, { title, body: "詳細の本文" });

	await page.goto(APP);
	await page.getByRole("link", { name: title }).click();
	await expect(page).toHaveURL(`${APP}/${id}`);
	await expect(page).toHaveTitle(title);
	await expect(page.getByText("詳細の本文")).toBeVisible();

	await page.getByRole("link", { name: "← 一覧に戻る" }).click();
	await expect(page).toHaveURL(`${APP}/`);
});

test("存在しない記事は 404 になる", async ({ page }) => {
	const response = await page.goto(`${APP}/not-found`);
	expect(response?.status()).toBe(404);
});
