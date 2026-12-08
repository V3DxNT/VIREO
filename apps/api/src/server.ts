import "dotenv/config";
import { app } from "./app/app.js";
import type { Server } from "node:http";

const PORT:number = Number(process.env.EXPRESS_PORT || "3000");

function startServer() {
  try {

    if(PORT <1 && PORT >65535){
      throw new Error("PORT IS UNBOUND")
    }
    const server:Server = app.listen(
      PORT,
      () => {
        console.log("Server is running on the PORT:", PORT);
      },
    );

    process.on("SIGTERM", () => {
      console.log("SIGTERM received. Shutting down gracefully...");
      server.close(() => {
        console.log("Server closed.");
        process.exit(0);
      });
    });

    process.on("SIGINT", () => {
      console.log("SIGINT received. Shutting down gracefully...");
      server.close(() => {
        console.log("Server closed.");
        process.exit(0);
      });
    });
  } catch (e: unknown) {
    console.log(e);
    process.exit(1);
  }
}

startServer();
