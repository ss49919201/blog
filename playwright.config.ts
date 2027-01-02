import { defineConfig, devices } from "@playwright/test";

const ci = !!process.env.CI;

const server = (script: string, url: string) => ({
	command: `pnpm ${script}`,
	url,
	env: { D1_STATE: "e2e" },
	timeout: 180_000, // 初回は Go のビルドに時間がかかる
	reuseExistingServer: false, // 開発用の D1 を使うサーバーに書き込まない
	// 既定の SIGKILL だと cf dev が起動した Vite が残り、テストが終了しない
	gracefulShutdown: { signal: "SIGTERM" as const, timeout: 5_000 },
});

export default defineConfig({
	testDir: "e2e",
	forbidOnly: ci,
	workers: 1, // 2 つのサイトが 1 つのローカル D1 を共有しているため
	reporter: ci ? [["github"], ["html", { open: "never" }]] : "list",
	use: { ...devices["Desktop Chrome"], locale: "ja-JP", trace: "retain-on-failure" },
	webServer: [
		server("dev:app", "http://localhost:8787"),
		server("dev:admin", "http://localhost:8788"),
	],
});
