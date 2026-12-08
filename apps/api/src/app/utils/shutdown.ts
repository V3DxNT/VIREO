import type { Bot } from "grammy";
import type { Server } from "node:http";

async function shutdown(
  signal: string,
  bot: Bot,
  server: Server,
  exitCode: number = 0,
): Promise<void> {
  console.log(`${signal}: Shutting down VIREO...`);

  try {
    if (bot.isRunning()) {
      await bot.stop();
    }

    console.log("Telegram bot stopped");

    await new Promise<void>((resolve, reject) => {
      server.close((error) => {
        if (error) {
          reject(error);
        } else {
          resolve();
        }
      });
    });

    console.log("Express server closed");
    process.exit(exitCode);
  } catch {
    console.error("Graceful shutdown failed");
    process.exit(1);
  }
}

export { shutdown };
