export type MedicalField = { value:string; public:boolean };
export type Profile = {version:number; fields:Record<string,MedicalField>; published:boolean};
export class ApiError extends Error { constructor(public status:number,message:string){super(message);} }
export async function api<T>(path:string,method="GET",body?:unknown,csrf=""):Promise<T>{
 const r=await fetch(`/api/v1/${path}`,{method,credentials:"same-origin",cache:"no-store",headers:{"Content-Type":"application/json","X-CSRF-Token":csrf},body:body===undefined?undefined:JSON.stringify(body)});
 let result;try{result=await r.json();}catch{throw new ApiError(r.status,"The service is unavailable. No medical data can be shown.");}
 if(!r.ok) throw new ApiError(r.status,result.error||"Request failed");return result as T;
}
