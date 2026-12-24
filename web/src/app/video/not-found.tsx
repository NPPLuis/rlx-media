import { NotAvailable } from "@/components/shell/not-available";

export default function VideoNotFound() {
  return (
    <main className="flex flex-1 flex-col">
      <NotAvailable what="video" />
    </main>
  );
}
