import type { Subjects } from "../types/scraper.types.js";

function isSubject(data: unknown): data is Subjects {
  if (typeof data !== "object" || data === null) {
    return false;
  }
  if (!("code" in data) || typeof data.code !== "string") {
    return false;
  }

  if (!("name" in data) || typeof data.name !== "string") {
    return false;
  }

  if (
    !("cie" in data) ||
    typeof data.cie !== "number" ||
    !Number.isFinite(data.cie)
  ) {
    return false;
  }

  if (
    !("attendance" in data) ||
    typeof data.attendance !== "number" ||
    !Number.isFinite(data.attendance)
  ) {
    return false;
  }

  if (data.attendance < 0 || data.attendance > 100) {
    return false;
  }

  return true;
}

export { isSubject };
