<?php

namespace Treino\Services\Failures;


/**
 * Input rejected by validation — carries the messages per field.
 */
final class Invalid extends Failure
{
   // * Data
   /** @var array<string,array<int,string>> */
   public readonly array $errors;


   /**
    * @param array<string,array<int,string>> $errors
    */
   public function __construct (array $errors)
   {
      parent::__construct('Dados inválidos.');

      // * Data
      $this->errors = $errors;
   }
}
