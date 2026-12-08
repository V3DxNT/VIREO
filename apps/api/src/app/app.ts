import express, { type Express } from "express";
import helmet from "helmet"
import { telegramRouter } from "./routes/telegram.route.js";
import { scrapeRouter } from "./routes/scraper.routes.js";

const app:Express = express()
app.use(express.json({ limit: "16kb" }))
app.use(helmet())


app.use("/api",telegramRouter)
app.use("/api",scrapeRouter)

app.get("/api/health", (req:express.Request,res:express.Response)=>{
    res.status(200).json({
        msg: "ALL GOOD"
    })

})

export {
    app
}