import express, {type  Router } from "express"
import { telegramHandler } from "../handlers/telegram.handler.js";

const telegramRouter:Router = express.Router()

telegramRouter.post("/telegram", telegramHandler)

export {
    telegramRouter
}