import type { DashboardData } from "../types/scraper.types.js";
import { isSubject } from "./checkSubjectsData.js";

function isDashboardData(data: unknown): data is DashboardData {
  if (typeof data !== "object" || data === null) {
    return false;
  }

  if (!("usn" in data) || typeof data.usn !== "string") {
    return false;
  }
  if (!("name" in data) || typeof data.name !== "string") {
    return false;
  }

  if (!("subjects" in data) || !Array.isArray(data.subjects)) {
    return false;
  }

  if (data.subjects.length === 0 || !data.subjects.every(isSubject)) {
    return false;
  }
  return true;
}

export { isDashboardData };
