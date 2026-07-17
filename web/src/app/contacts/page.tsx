"use client";

import { AddContactForm } from "@/components/AddContactForm";
import { ContactList } from "@/components/ContactList";
import { CsvUploader } from "@/components/CsvUploader";

export default function ContactsPage() {
  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-3xl font-bold tracking-tight">Contacts</h1>
        <p className="text-muted-foreground mt-2">Manage your mailing list subscribers.</p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-8">
        <div className="md:col-span-1 space-y-4">
          <AddContactForm />
          <CsvUploader />
        </div>
        <div className="md:col-span-2">
          <ContactList />
        </div>
      </div>
    </div>
  );
}
