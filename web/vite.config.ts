import { svelte } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';

const apiTarget = process.env.API_URL || 'http://127.0.0.1:8080';

// https://vite.dev/config/
export default defineConfig({
	plugins: [tailwindcss(), svelte()],
	server: {
		proxy: {
			'/api': {
				target: apiTarget,
				changeOrigin: true,
				ws: true
			}
		}
	}
});
