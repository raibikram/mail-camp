import { useMutation, useQueryClient } from "@tanstack/react-query";
import { contactService } from "@/lib/contactService";
import { toast } from "sonner";
import { isAxiosError } from "axios";

export function useAddContact() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ name, email }: { name: string; email: string }) =>
      contactService.createContact(name, email),
    onSuccess: () => {
      toast.success("Contact added successfully!");
      // Invalidate and refetch contacts
      queryClient.invalidateQueries({ queryKey: ["contacts"] });
    },
    onError: (error: unknown) => {
      const msg = isAxiosError(error) ? error.response?.data : "Failed to add contact";
      toast.error(typeof msg === "string" ? msg : "Failed to add contact");
    },
  });
}
