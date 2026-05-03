import { deleteAccessToken } from "../../lib/accessToken";
import React from "react";

const Error: React.FC = () => {
  deleteAccessToken()
  return <div>Error...</div>
}

export default Error;
