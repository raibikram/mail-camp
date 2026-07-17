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
    const response = await api.post("/contacts/import", formData, {
      headers: { "Content-Type": "multipart/form-data" },
    });
    return response.data;
  },
};
