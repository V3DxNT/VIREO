import "dotenv/config";
import { app } from "./app/app.js";
import type { Server } from "node:http";
import { shutdown } from "./app/utils/shutdown.js";
import { telegramBot } from "./app/services/telegram.js";
import { Bot } from "grammy";

const PORT: number = Number(process.env.EXPRESS_PORT || "3000");

function startServer() {
  try {
    if (PORT < 1 || PORT > 65535) {
      throw new Error("PORT IS UNBOUND");
    }

    const bot = telegramBot();
    const server: Server = app.listen(PORT, (error?: Error) => {
      if (error) {
        console.error("Express startup failed");
        process.exit(1);
      }

      console.log("Express running on port:", PORT);
    });

    let isShuttingDown = false

    const stop = (signal: string, exitCode = 0): void => {
      if (isShuttingDown) {
        return;
      }

      isShuttingDown = true;
      void shutdown(signal, bot, server, exitCode);
    };

    process.on("SIGTERM", () => stop("SIGTERM"));
    process.on("SIGINT", () => stop("SIGINT"));

    bot.catch((err) => {
      console.error("Telegram update failed");
    });

    bot
      .start({
        onStart: (botInfo) => {
          console.log(`Telegram bot @${botInfo.username} is running`);
        },
      })
      .catch(() => {
        console.error("Telegram polling failed");
        process.kill(process.pid, "SIGTERM");
      });
  } catch (e: unknown) {
    console.log(e);
    process.exit(1)
  }
}

startServer();
