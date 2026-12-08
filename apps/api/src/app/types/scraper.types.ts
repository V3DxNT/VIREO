interface ScrapeRequest {
  usn: string;
  dob: string;
  token: string;
}

interface Subjects {
  code: string;
  name: string;
  attendance: number;
  cie: number;
}

interface DashboardData {
  usn: string;
  name? : string;
  dob: string;
  subjects: Array<Subjects>;
}

export type { ScrapeRequest, Subjects, DashboardData };
