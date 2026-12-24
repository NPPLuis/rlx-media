import { NotAvailable } from "@/components/shell/not-available";

export default function DesignNotFound() {
  return (
    <main className="flex flex-1 flex-col">
      <NotAvailable what="design" />
    </main>
  );
}
