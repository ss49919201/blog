import { bindings, defineConfig } from "cf/config";
import pkg from "../../package.json" with { type: "json" };

export default defineConfig({
	worker: {
		name: "blog-admin",
		entrypoint: "build/worker.mjs",
		compatibilityDate: "2026-11-17",
		observability: { enabled: true },
		env: {
			DB: bindings.d1({ name: "blog", id: pkg.config.databaseId }),
		},
	},
});
