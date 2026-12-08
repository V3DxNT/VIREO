import { Bot } from "grammy";
import type { RegistrationState } from "../types/telegram.types.js";
import { scrapeStudent } from "./scraper.js";

const telegramBot = (): Bot => {
  const token = process.env.TELEGRAM_BOT_TOKEN;
  const scraperToken = process.env.API_WEBHOOK_SECRET;
  const ownerId = Number(process.env.TELEGRAM_OWNER_ID);

  if (
    !token ||
    !scraperToken ||
    !Number.isSafeInteger(ownerId) ||
    ownerId <= 0
  ) {
    throw new Error("Missing or invalid configuration");
  }

  const bot = new Bot(token);

  let state: RegistrationState | null = null;
  let usn = "";

  bot.command("start", async (ctx) => {
    console.log("Telegram user ID:", ctx.from?.id);
    if (ctx.from?.id !== ownerId || ctx.chat.type !== "private") {
      return;
    }

    usn = "";
    state = "AWAITING_USN";

    await ctx.reply("Welcome to VIREO!\nEnter your USN:");
  });

  bot.on("message:text", async (ctx) => {
    if (ctx.from.id !== ownerId || ctx.chat.type !== "private") {
      return;
    }

    const message = ctx.message.text.trim();

    if (state === "AWAITING_USN") {
      if (!/^[A-Z0-9]+$/i.test(message)) {
        await ctx.reply("Enter a valid USN.");
        return;
      }

      usn = message.toUpperCase();
      state = "AWAITING_DOB";

      await ctx.reply("Enter your DOB (DD-MM-YYYY):");
      return;
    }

    if (state === "AWAITING_DOB") {
      const dob = message;

      if (!/^\d{2}-\d{2}-\d{4}$/.test(dob)) {
        await ctx.reply("Use DD-MM-YYYY format.");
        return;
      }

      state = "VERIFYING";

      try {
        await ctx.deleteMessage().catch(() => undefined);
        await ctx.reply("Fetching your academic data...");

        const dashboard = await scrapeStudent(usn, dob, scraperToken);

        let report = `📊 VIREO Academic Report\n\n`;
        report += `Name: ${dashboard.name}\n`;
        report += `USN: ${dashboard.usn}\n\n`;

        for (const subject of dashboard.subjects) {
          report += `${subject.name}\n`;
          report += `Attendance: ${subject.attendance}%\n`;
          report += `CIE: ${subject.cie}\n\n`;
        }

        await ctx.reply(report);
      } catch {
        console.error("Dashboard retrieval failed");
        await ctx.reply("Unable to fetch data. Use /start to retry.");
      } finally {
        state = null;
        usn = "";
      }
    }
  });

  return bot;
};

export { telegramBot };
