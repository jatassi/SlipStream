import { useState } from "react";
import { z } from "zod";

import { isProblem } from "../api/errors";
import { useClockValue } from "../ui/clock";

const Carried = z.object({ seconds: z.number() });

/** The seconds a search-limit problem says to wait, or undefined for any other error. */
export function searchLimitOf(error: unknown): number | undefined {
  const carried = isProblem(error, "searching_too_often")
    ? Carried.safeParse(error.body)
    : undefined;
  return carried?.success === true ? carried.data.seconds : undefined;
}

/** The seconds left of wait, counted from the first render down to 0. */
export function useSecondsLeft(wait: number): number {
  const [until] = useState(() => Date.now() + wait * 1000);
  return useClockValue("second", (now) => Math.max(0, Math.ceil((until - now.getTime()) / 1000)));
}
