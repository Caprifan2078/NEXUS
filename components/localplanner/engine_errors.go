package localplanner

import (
 "context"
 "errors"
 "fmt"
 "net"
 "net/http"
)

// Only the status is retained. An upstream error body may contain private
// input or server internals and must never be shown in the workspace.
type localEngineHTTPError struct{status int}
func(e *localEngineHTTPError)Error()string{return fmt.Sprintf("Ollama HTTP %d",e.status)}

func chatFailure(err error)(int,string){
 if errors.Is(err,errChatContextFull){return http.StatusRequestEntityTooLarge,"Токены запроса не оставляют места для ответа модели. Сократите текст или включите сокращённый контекст. Черновик остался в поле ввода."}
 if errors.Is(err,errChatCountUnavailable){return http.StatusBadGateway,"Не удалось проверить число токенов локальной модели. Генерация не запускалась. Повторите запрос или проверьте движок. Черновик остался в поле ввода."}
 var timeout net.Error
 if errors.Is(err,context.DeadlineExceeded)||errors.As(err,&timeout)&&timeout.Timeout(){
  return http.StatusGatewayTimeout,"Модель не успела ответить. Сократите контекст или выберите более быструю модель. Черновик остался в поле ввода."
 }
 var upstream *localEngineHTTPError
 if errors.As(err,&upstream)&&upstream!=nil{
  switch upstream.status{
  case 408,504:
   return http.StatusGatewayTimeout,"Модель не успела ответить. Сократите контекст или выберите более быструю модель. Черновик остался в поле ввода."
  case 429:
   return http.StatusTooManyRequests,"Локальный движок занят. Повторите запрос после завершения вычислений. Черновик остался в поле ввода."
  case 413:
   return http.StatusRequestEntityTooLarge,"Локальный движок отклонил размер запроса. Сократите текст или включите недавний контекст. Черновик остался в поле ввода."
  case 400,422:
   return http.StatusBadGateway,"Локальный движок отклонил запрос. Проверьте модель и попробуйте сократить контекст. Черновик остался в поле ввода."
  case 503:
   return http.StatusServiceUnavailable,"Локальный движок временно недоступен. Проверьте его состояние. Черновик остался в поле ввода."
  }
 }
 return http.StatusBadGateway,"Не удалось получить ответ локальной модели."
}
