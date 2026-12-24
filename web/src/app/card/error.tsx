"use client";

import { CannotLoad } from "@/components/loyalty/customer/cannot-load";

export default function CustomerError({ retry }: { error: unknown; retry: () => void }) {
  return <CannotLoad retry={retry} />;
}
