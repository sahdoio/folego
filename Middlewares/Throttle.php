<?php

namespace Treino\Middlewares;


use Closure;

use Bootgly\WPI\Nodes\HTTP_Server_CLI\Request;
use Bootgly\WPI\Nodes\HTTP_Server_CLI\Response;
use Bootgly\WPI\Nodes\HTTP_Server_CLI\Router\Middleware;
use Bootgly\WPI\Nodes\HTTP_Server_CLI\Router\Middlewares\RateLimit;
use Web\API\Problem;


/**
 * The framework RateLimit, answering its 429 as problem+json (FR-012)
 * instead of the core's plain-text body. `Retry-After` is kept.
 */
class Throttle implements Middleware
{
   // * Config
   public private(set) RateLimit $RateLimit;


   public function __construct (RateLimit $RateLimit)
   {
      // * Config
      $this->RateLimit = $RateLimit;
   }

   /**
    * @param Request $Request
    * @param Response $Response
    */
   public function process (object $Request, object $Response, Closure $Next): object
   {
      $passed = false;
      $Result = $this->RateLimit->process($Request, $Response, function (object $Request, object $Response) use ($Next, &$passed): object {
         $passed = true;

         return $Next($Request, $Response);
      });

      // ? Limited — the request never reached the handler
      if ($passed === false && $Response->code === 429) {
         return new Problem(429, detail: 'Muitas tentativas. Aguarde um pouco e tente novamente.')->render($Response);
      }

      // :
      return $Result;
   }
}
