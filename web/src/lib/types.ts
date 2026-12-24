/** A resource as sent by GET /api/v1/catalog (Go field names, no JSON tags). */
export interface Resource {
  ID: string;
  Name: string;
  Description: string;
  URL: string;
  Icon: string;
  Logo: string;
  Group: string;
  DisplayName: string;
  Authorized: boolean;
  /** "healthy" or "unreachable" once checked, "unknown" otherwise */
  Health: string;
  Kind: "" | "app" | "service" | "task";
  // Only for administrators
  Source: string;
  Containers: { Name: string; Image: string }[] | null;
}

/** GET /api/v1/me */
export interface Me {
  username: string;
  groupByDefault: boolean;
  admin: boolean;
  dozzleUrl: string;
}
