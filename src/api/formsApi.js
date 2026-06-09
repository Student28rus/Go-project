import { postJson } from "./api";

export const createOrder = (data) => postJson("/api/order", data);
