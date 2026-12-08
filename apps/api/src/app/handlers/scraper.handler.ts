import type { Request, Response } from "express";
import type { DashboardData } from "../types/scraper.types.js";
import { scrapeStudent } from "../services/scraper.js";

const scrapeHandler = async (req: Request, res: Response): Promise<void> => {
  const body: unknown = req.body;

  if (
    typeof body !== "object" ||
    body === null ||
    !("usn" in body) ||
    typeof body.usn !== "string" ||
    !("dob" in body) ||
    typeof body.dob !== "string"
  ) {
    res.status(400).json({
      error: "Invalid request body",
    });
    return;
  }

  const usn = body.usn.trim().toUpperCase();
  const dob = body.dob.trim();

  if (!usn || !dob) {
    res.status(400).json({
      error: "USN and DOB are required",
    });
    return;
  }

  const token = process.env.API_WEBHOOK_SECRET;

  if (!token) {
    res.status(500).json({
      error: "Internal server configuration error",
    });
    return;
  }

  try {
    const dashboard: DashboardData = await scrapeStudent(usn, dob, token);

    res.status(200).json(dashboard);
  } catch (e: unknown) {
    console.error("Scraper request failed");

    res.status(502).json({
      error: "Unable to retrieve student dashboard",
    });
  }
};

export { scrapeHandler };
