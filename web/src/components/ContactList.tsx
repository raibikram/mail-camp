"use client";

import { useContacts } from "@/hooks/queries/useContacts";
import { Contact } from "@/lib/api";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { DataTable } from "@/components/ui/data-table";
import { Users } from "lucide-react";
import { ColumnDef } from "@tanstack/react-table";

// Define the columns for the data table
const columns: ColumnDef<Contact>[] = [
  {
    accessorKey: "name",
    header: "Name",
    cell: ({ row }) => <div className="font-medium">{row.getValue("name")}</div>,
  },
  {
    accessorKey: "email",
    header: "Email",
  },
  {
    accessorKey: "created_at",
    header: () => <div className="text-right">Added</div>,
    cell: ({ row }) => {
      const date = new Date(row.getValue("created_at"));
      return <div className="text-right text-muted-foreground text-sm">{date.toLocaleDateString()}</div>;
    },
  },
];

export function ContactList() {
  const { data: contacts = [], isLoading, isError } = useContacts();

  return (
    <Card className="h-full">
      <CardHeader className="flex flex-row items-center justify-between">
        <CardTitle className="flex items-center gap-2">
          <Users className="w-5 h-5 text-primary" />
          Mailing List
        </CardTitle>
        <span className="bg-muted text-muted-foreground px-2 py-1 rounded-full text-xs font-medium">
          {contacts.length} {contacts.length === 1 ? "contact" : "contacts"}
        </span>
      </CardHeader>
      <CardContent>
        {isLoading ? (
          <div className="flex justify-center p-8 text-muted-foreground">Loading contacts...</div>
        ) : isError ? (
          <div className="flex justify-center p-8 text-red-500">Failed to load contacts.</div>
        ) : (
          <DataTable columns={columns} data={contacts} />
        )}
      </CardContent>
    </Card>
  );
}
