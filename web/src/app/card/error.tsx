"use client";

import { CannotLoad } from "@/components/loyalty/customer/cannot-load";

export default function CustomerError({ reset }: { error: Error; reset: () => void }) {
  return <CannotLoad retry={reset} />;
}
