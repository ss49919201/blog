import { expect, test } from "@playwright/test";
import { ADMIN, APP, createPost, fillPost, unique } from "./helpers";

test("記事を作成すると、両方のサイトの一覧に表示される", async ({ page }) => {
	const title = unique("作成");
	await page.goto(ADMIN);
	await page.getByRole("link", { name: "新規作成" }).click();
	await fillPost(page, { title, body: "作成した本文", publishedAt: "2027-01-01" });
	await page.getByRole("button", { name: "保存" }).click();
	await expect(page.getByRole("status")).toHaveText("保存しました");

	await page.getByRole("link", { name: "← 一覧に戻る" }).click();
	await expect(page.getByRole("row").filter({ hasText: title })).toContainText("2027-01-01");

	await page.goto(APP);
	await expect(page.getByRole("listitem").filter({ hasText: title })).toContainText("2027/01/01");
});

test("記事を更新すると、公開サイトに反映される", async ({ page }) => {
	const id = await createPost(page, { title: unique("更新前"), body: "古い本文" });
	const title = unique("更新後");
	await fillPost(page, { title, body: "新しい本文", publishedAt: "2027-02-03" });
	await page.getByRole("button", { name: "保存" }).click();
	await expect(page.getByLabel("タイトル")).toHaveValue(title);

	await page.goto(`${APP}/${id}`);
	await expect(page.getByRole("heading", { name: title })).toBeVisible();
	await expect(page.getByRole("article")).toContainText("2027/02/03");
	await expect(page.getByRole("article")).toContainText("新しい本文");
	await expect(page.getByRole("article")).not.toContainText("古い本文");
});

test("記事を削除すると、両方のサイトから消える", async ({ page }) => {
	const title = unique("削除");
	const id = await createPost(page, { title });
	page.once("dialog", (dialog) => dialog.accept());
	await page.getByRole("button", { name: "削除" }).click();

	await expect(page.getByRole("heading", { name: "記事一覧" })).toBeVisible();
	await expect(page.getByText(title)).toHaveCount(0);
	const response = await page.goto(`${APP}/${id}`);
	expect(response?.status()).toBe(404);
});

test("削除の確認でキャンセルすると、記事は残る", async ({ page }) => {
	const title = unique("削除しない");
	const id = await createPost(page, { title });
	let message = "";
	page.once("dialog", async (dialog) => {
		message = dialog.message();
		await dialog.dismiss();
	});
	await page.getByRole("button", { name: "削除" }).click();

	expect(message).toBe("この記事を削除しますか？");
	await page.goto(`${APP}/${id}`);
	await expect(page.getByRole("heading", { name: title })).toBeVisible();
});

test("未入力のままでは送信されない", async ({ page }) => {
	await page.goto(`${ADMIN}/posts/new`);
	let posted = false;
	page.on("request", (request) => {
		posted ||= request.method() === "POST";
	});
	await page.getByRole("button", { name: "保存" }).click();

	await expect(page.getByLabel("タイトル")).toBeFocused();
	expect(posted).toBe(false);
});

test("空白だけのタイトルはエラーになり、入力した内容は残る", async ({ page }) => {
	await page.goto(`${ADMIN}/posts/new`);
	await fillPost(page, { title: "   ", body: "消えてほしくない本文", publishedAt: "2027-01-01" });
	await page.getByRole("button", { name: "保存" }).click();

	await expect(page.getByRole("alert")).toHaveText("タイトルを入力してください");
	await expect(page.getByLabel("本文")).toHaveValue("消えてほしくない本文");
	await expect(page.getByLabel("公開日")).toHaveValue("2027-01-01");
});

test("存在しない記事の編集画面は 404 になる", async ({ page }) => {
	const response = await page.goto(`${ADMIN}/posts/not-found/edit`);
	expect(response?.status()).toBe(404);
});
