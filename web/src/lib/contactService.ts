import { api, Contact } from "@/lib/api";

export interface ImportResult {
  imported: number;
  message: string;
}

export const contactService = {
  getContacts: async (): Promise<Contact[]> => {
    const response = await api.get("/contacts");
    return response.data || [];
  },
  createContact: async (name: string, email: string): Promise<void> => {
    await api.post("/contacts", { name, email });
  },
  importCSV: async (file: File): Promise<ImportResult> => {
    const formData = new FormData();
    formData.append("file", file);
    // Let the browser set multipart boundary — do not force Content-Type.
    const response = await api.post("/contacts/import", formData);
    return response.data;
  },
};
