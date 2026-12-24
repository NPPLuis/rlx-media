import type { Metadata } from "next";
import Link from "next/link";

import { RegisterForm } from "../forms";

export const metadata: Metadata = { title: "Create an account, rlx media" };

export default function RegisterPage() {
  return (
    <>
      <div className="mb-10 text-center">
        <h1 className="text-4xl font-semibold">Create an account</h1>
        <p className="mt-3 text-muted-foreground">
          Already have one?{" "}
          <Link href="/login" className="text-link underline-offset-4 hover:underline">
            Sign in
          </Link>
        </p>
      </div>
      <RegisterForm />
    </>
  );
}
