import { expect, test } from "@playwright/test";
import { APP, createPost, unique } from "./helpers";

test("Markdown が HTML として表示される", async ({ page }) => {
	const body = [
		"## 見出し",
		"**太字**と`コード`と[リンク](https://example.com/)",
		"- 項目1\n- 項目2",
		"```go\nfunc main() {}\n```",
		"| 列 |\n| --- |\n| 値 |",
	].join("\n\n");
	const id = await createPost(page, { body });
	await page.goto(`${APP}/${id}`);

	const article = page.getByRole("article");
	await expect(article.getByRole("heading", { level: 2, name: "見出し" })).toBeVisible();
	await expect(article.locator("strong")).toHaveText("太字");
	await expect(article.locator("p code")).toHaveText("コード");
	await expect(article.getByRole("link", { name: "リンク" })).toHaveAttribute("href", "https://example.com/");
	await expect(article.getByRole("listitem")).toHaveText(["項目1", "項目2"]);
	await expect(article.locator("pre code")).toHaveText("func main() {}\n");
	await expect(article.locator("td")).toHaveText("値");
});

test("本文の改行が表示に反映され、編集画面には原文が残る", async ({ page }) => {
	const body = "\n一行目\n二行目";
	const id = await createPost(page, { body });
	await expect(page.getByLabel("本文")).toHaveValue(body);

	await page.goto(`${APP}/${id}`);
	// toHaveText は改行と空白を区別しないので、表示上のテキストをそのまま比べる
	expect(await page.locator(".body p").innerText()).toBe("一行目\n二行目");
});

test("タイトルと本文に書いた HTML やスクリプトは動かない", async ({ page }) => {
	let dialogs = 0;
	page.on("dialog", async (dialog) => {
		dialogs++;
		await dialog.dismiss();
	});
	const title = unique("<img src=x onerror=alert(1)>");
	const body = [
		"<script>alert(1)</script>",
		"<img src=x onerror=alert(1)>",
		"[危険なリンク](javascript:alert(1))",
		"安全な本文",
	].join("\n\n");
	const id = await createPost(page, { title, body });
	await page.goto(`${APP}/${id}`);

	await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);
	await expect(page.getByText("安全な本文")).toBeVisible();
	await expect(page.locator("script, img")).toHaveCount(0);
	await expect(page.locator('[href^="javascript:"]')).toHaveCount(0);
	expect(dialogs).toBe(0);
});

test("スマートフォンの幅で、長いコードがページをはみ出さない", async ({ page }) => {
	const id = await createPost(page, { body: `\`\`\`\n${"long ".repeat(100)}\n\`\`\`` });
	await page.setViewportSize({ width: 375, height: 667 });
	await page.goto(`${APP}/${id}`);

	const scrollable = (selector: string) =>
		page.locator(selector).evaluate((el) => el.scrollWidth > el.clientWidth);
	expect(await scrollable("html")).toBe(false);
	expect(await scrollable(".body pre")).toBe(true);
});
