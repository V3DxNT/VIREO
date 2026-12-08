type RegistrationState =
    | "AWAITING_USN"
    | "AWAITING_DOB"
    | "VERIFYING";

interface RegistrationSession {
    state: RegistrationState;
    usn?: string;
}

export type {
    RegistrationState,
    RegistrationSession
}