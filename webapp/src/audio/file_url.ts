import { getSiteBasePath } from "../api/site_base_path";

export function getMattermostFileUrl(fileId: string): string {
  return `${getSiteBasePath()}/api/v4/files/${encodeURIComponent(fileId)}`;
}
