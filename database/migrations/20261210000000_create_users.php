<?php

use Bootgly\ADI\Databases\SQL\Builder\Expression;
use Bootgly\ADI\Databases\SQL\Schema\Auxiliaries\Keys;
use Bootgly\ADI\Databases\SQL\Schema\Auxiliaries\Types;
use Bootgly\ADI\Databases\SQL\Schema\Blueprint;
use Bootgly\ADI\Databases\SQL\Schema\Migrating;
use Bootgly\ADI\Databases\SQL\Schema\Migration;


return new Migration(
   Up: function (Migrating $Schema) {
      return $Schema->create('users', function (Blueprint $Table): void {
         $Table->add('id', Types::BigInteger)->generate()->constrain(Keys::Primary);
         $Table->add('name', Types::String)->limit(120)->default = new Expression("''");
         // ! Unique index — the only duplicate gate (Security\Users::enroll relies on it)
         $Table->add('email', Types::String)->limit(254)->constrain(Keys::Unique);
         // ! Column names `password` / `email_verified_at` are the Security\Users defaults
         $Table->add('password', Types::String)->limit(255);
         $Table->add('email_verified_at', Types::BigInteger)->nullable = true;
         $Table->add('created_at', Types::Timestamp)->default = new Expression('CURRENT_TIMESTAMP');
      });
   },
   Down: fn (Migrating $Schema) => $Schema->drop('users')
);
