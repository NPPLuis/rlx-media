import type { Metadata } from "next";
import Link from "next/link";

import { RegisterForm } from "../forms";

export const metadata: Metadata = { title: "Create an account, rlx media" };

export default function RegisterPage() {
  return (
    <>
      <div className="mb-8 text-center">
        <h1 className="text-2xl font-semibold tracking-tight">Create an account</h1>
        <p className="mt-2 text-sm text-muted-foreground">
          Already have one?{" "}
          <Link href="/login" className="text-foreground underline underline-offset-4">
            Sign in
          </Link>
        </p>
      </div>
      <RegisterForm />
    </>
  );
}
