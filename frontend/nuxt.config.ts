// https://nuxt.com/docs/api/configuration/nuxt-config
import tailwindcss from "@tailwindcss/vite";

export default defineNuxtConfig({
  css: ["~/assets/css/main.css"],
  vite: {
    plugins: [tailwindcss()],
  },
  runtimeConfig: {
    public: {
      apiBaseUrl: "/api/v1",
    },
  },
  routeRules: {
    "/api/v1/**": {
      proxy: "http://localhost:8080/api/v1/**",
    },
  },
});
