import { execFileSync } from "node:child_process";
import { resolve } from "node:path";
import type { Plugin } from "vite";

const root = import.meta.dirname;

// apps/<name> の Go を Wasm にビルドする Vite プラグイン。
// dev 中は Go・テンプレート・CSS が変わるたびにビルドし直す。
export function go(name: string): Plugin {
	const build = () =>
		execFileSync(resolve(root, "scripts/build.sh"), [name], { stdio: "inherit" });
	const sources = [
		resolve(root, "apps", name, "main.go"),
		resolve(root, "apps", name, "web"),
		resolve(root, "internal"),
	];

	return {
		name: "go",
		enforce: "pre",
		config() {
			// サーバーの再起動でも呼ばれる。そこでビルドすると出力の変更で再起動が繰り返されるため、
			// 起動時の 1 回だけにする（以降は下の rebuild が行う）
			if (process.env.GO_WASM_BUILT === name) return;
			build();
			process.env.GO_WASM_BUILT = name;
		},
		configureServer(server) {
			let timer: NodeJS.Timeout | undefined;
			const rebuild = (file: string) => {
				if (!sources.some((s) => file.startsWith(s)) || file.endsWith("_test.go")) return;
				clearTimeout(timer);
				timer = setTimeout(async () => {
					try {
						build();
					} catch {
						// コンパイルエラーは go が表示済み。直るまで前回のビルドで動かし続ける
						return;
					}
					await server.restart();
				}, 100);
			};
			server.watcher.add(sources);
			server.watcher.on("change", rebuild);
			server.watcher.on("unlink", rebuild);
		},
	};
}
