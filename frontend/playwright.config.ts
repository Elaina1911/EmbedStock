import {defineConfig} from '@playwright/test'
export default defineConfig({
 testDir:'./e2e',workers:1,retries:0,
 // PW_CHANNEL=chrome runs the installed browser instead of a Playwright download.
 use:{baseURL:'http://127.0.0.1:18080',trace:'retain-on-failure',channel:process.env.PW_CHANNEL},
})
