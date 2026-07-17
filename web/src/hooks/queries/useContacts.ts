import { useQuery } from "@tanstack/react-query";
import { contactService } from "@/lib/contactService";
import { Contact } from "@/lib/api";

export function useContacts() {
  return useQuery<Contact[]>({
    queryKey: ["contacts"],
    queryFn: contactService.getContacts,
  });
}
