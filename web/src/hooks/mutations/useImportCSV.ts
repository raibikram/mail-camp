import { useMutation, useQueryClient } from "@tanstack/react-query";
import { contactService } from "@/lib/contactService";
import { toast } from "sonner";
import { isAxiosError } from "axios";

export function useImportCSV() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (file: File) => contactService.importCSV(file),
    onSuccess: (data) => {
      toast.success(data.message);
      queryClient.invalidateQueries({ queryKey: ["contacts"] });
    },
    onError: (error: unknown) => {
      const msg = isAxiosError(error) ? error.response?.data : "Failed to import CSV";
      toast.error(typeof msg === "string" ? msg : "Failed to import CSV");
    },
  });
}
