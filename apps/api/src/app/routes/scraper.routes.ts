import express, {type  Router } from "express"

import { scrapeHandler } from "../handlers/scraper.handler.js";

const scrapeRouter : Router = express.Router()

scrapeRouter.post("/scrape", scrapeHandler)

export {
    scrapeRouter
}