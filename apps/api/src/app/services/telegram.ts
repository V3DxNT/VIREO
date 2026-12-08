import { Bot } from "grammy";
import type { Context } from "grammy";

const telegramBot= () : Bot =>  {
  const token = process.env.TELEGRAM_BOT_TOKEN;
  if (!token || !token.trim()) {
    throw new Error("Missing Telegram bot token");
}
  const bot = new Bot(token);

  bot.command("start", async (ctx: Context) => {
    await ctx.reply("Welcome to VIREO!");
  });



  return bot;
}

export {telegramBot};
